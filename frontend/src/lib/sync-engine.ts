import { ApiError } from "@/lib/api";
import {
  cacheGet,
  cacheSet,
  getOrCreateDeviceId,
  metaGet,
  metaSet,
  outboxDelete,
  outboxList,
  outboxPut,
} from "@/lib/offline-db";
import { syncService } from "@/services/sync";
import type { FieldReportInput, OutboxEntry } from "@/types";

export const SYNC_EVENT = "rdo:sync-changed";

export function notifySyncChanged(): void {
  if (typeof window !== "undefined") {
    window.dispatchEvent(new CustomEvent(SYNC_EVENT));
  }
}

function detectPlatform(): "android" | "ios" | "desktop" {
  if (typeof navigator === "undefined") return "desktop";
  const ua = navigator.userAgent.toLowerCase();
  if (ua.includes("android")) return "android";
  if (ua.includes("iphone") || ua.includes("ipad")) return "ios";
  return "desktop";
}

export function isNetworkError(err: unknown): boolean {
  if (err instanceof ApiError) return false;
  if (typeof navigator !== "undefined" && !navigator.onLine) return true;
  if (err instanceof TypeError) {
    return /fetch|network|load failed/i.test(err.message);
  }
  return false;
}

/**
 * Grava RDO localmente na fila IndexedDB sem descartar dados em falha de rede.
 */
export async function queueFieldReportOffline(
  payload: FieldReportInput,
  operation: "create" | "update",
): Promise<OutboxEntry> {
  const entry: OutboxEntry = {
    id: payload.id,
    operation,
    status: "pending",
    payload,
    attempts: 0,
    updated_at: new Date().toISOString(),
  };
  await outboxPut(entry);
  notifySyncChanged();
  return entry;
}

/**
 * Busca dados online atualizando o cache IndexedDB; em falha de rede, serve o cache local.
 */
export async function withOfflineCache<T>(
  cacheKey: string,
  fetcher: () => Promise<T>,
): Promise<T> {
  try {
    const fresh = await fetcher();
    await cacheSet(cacheKey, fresh).catch(() => {});
    return fresh;
  } catch (err) {
    if (isNetworkError(err)) {
      const cached = await cacheGet<T>(cacheKey);
      if (cached !== null) return cached;
    }
    throw err;
  }
}

export interface SyncRunSummary {
  synced: number;
  conflicts: number;
  errors: number;
  pulledReports: number;
}

/**
 * Envia pendências da outbox e executa pull para atualizar o cache local.
 * Nunca remove itens da outbox sem confirmação HTTP status === "synced".
 */
export async function syncNow(): Promise<SyncRunSummary> {
  const summary: SyncRunSummary = { synced: 0, conflicts: 0, errors: 0, pulledReports: 0 };
  const pending = (await outboxList()).filter((e) => e.status === "pending" || e.status === "error");

  if (pending.length > 0) {
    const deviceId = await getOrCreateDeviceId();
    for (const item of pending) {
      await outboxPut({ ...item, status: "syncing" });
    }
    notifySyncChanged();

    try {
      const resp = await syncService.push({
        device_id: deviceId,
        device_name: "Navegador RDO PWA",
        platform: detectPlatform(),
        app_version: "0.4.0-alpha",
        items: pending.map((e) => ({ operation: e.operation, field_report: e.payload })),
      });
      if (!Array.isArray(resp?.results)) {
        throw new ApiError(
          "Resposta incompatível em /api/v1/sync/push — reinicie o servidor backend Go para carregar a versão atual.",
          502,
        );
      }

      const byId = new Map(pending.map((e) => [e.id, e]));
      for (const res of resp.results) {
        const prev = byId.get(res.entity_id);
        if (!prev) continue;
        if (res.status === "synced") {
          await outboxDelete(prev.id);
          summary.synced++;
        } else if (res.status === "conflict") {
          await outboxPut({
            ...prev,
            status: "conflict",
            attempts: prev.attempts + 1,
            last_error: res.error,
            conflict_id: res.conflict_id,
            updated_at: new Date().toISOString(),
          });
          summary.conflicts++;
        } else {
          await outboxPut({
            ...prev,
            status: "error",
            attempts: prev.attempts + 1,
            last_error: res.error,
            updated_at: new Date().toISOString(),
          });
          summary.errors++;
        }
      }
    } catch (err) {
      // Falha de rede: devolve itens para pending sem perder nenhum dado local.
      for (const item of pending) {
        await outboxPut({ ...item, status: "pending", attempts: item.attempts + 1 });
      }
      notifySyncChanged();
      throw err;
    }
  }

  const pull = await syncService.pull();
  if (!Array.isArray(pull?.field_reports)) {
    throw new ApiError(
      "Resposta incompatível em /api/v1/sync/pull — reinicie o servidor backend Go para carregar a versão atual.",
      502,
    );
  }
  const isWoClosed = (st: string) => st === "completed" || st === "cancelled";
  const isActClosed = (st: string) => st === "done" || st === "cancelled";

  await Promise.all([
    cacheSet("projects", pull.projects),
    cacheSet("work_orders", pull.work_orders),
    cacheSet("work_orders:active", pull.work_orders.filter((item) => !isWoClosed(item.status))),
    cacheSet("work_orders:history", pull.work_orders.filter((item) => isWoClosed(item.status))),
    cacheSet("activities", pull.activities),
    cacheSet("activities:active", pull.activities.filter((item) => !isActClosed(item.status))),
    cacheSet("activities:history", pull.activities.filter((item) => isActClosed(item.status))),
    cacheSet("teams", pull.teams),
    cacheSet("checklist_templates", pull.checklist_templates),
    cacheSet("field_reports", pull.field_reports),
    metaSet("last_sync_at", pull.server_time),
  ]);
  summary.pulledReports = pull.field_reports.length;
  notifySyncChanged();
  return summary;
}

export async function getSyncStats(): Promise<{
  pendingCount: number;
  conflictCount: number;
  lastSyncAt: string | null;
}> {
  const [items, lastSyncAt] = await Promise.all([outboxList(), metaGet("last_sync_at")]);
  return {
    pendingCount: items.filter((i) => i.status === "pending" || i.status === "error" || i.status === "syncing").length,
    conflictCount: items.filter((i) => i.status === "conflict").length,
    lastSyncAt,
  };
}
