"use client";

import { useCallback, useEffect, useState } from "react";
import { ConflictCard } from "@/components/sync/ConflictCard";
import { ApiError } from "@/lib/api";
import { metaGet, outboxDelete, outboxList } from "@/lib/offline-db";
import { isNetworkError, notifySyncChanged, SYNC_EVENT, syncNow } from "@/lib/sync-engine";
import { syncService } from "@/services/sync";
import type { OutboxEntry, SyncConflict } from "@/types";

export default function SincronizacaoPage() {
  const [online, setOnline] = useState(true);
  const [outbox, setOutbox] = useState<OutboxEntry[]>([]);
  const [conflicts, setConflicts] = useState<SyncConflict[]>([]);
  const [lastSync, setLastSync] = useState<string | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [resolving, setResolving] = useState(false);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const loadState = useCallback(async () => {
    setOnline(typeof navigator === "undefined" ? true : navigator.onLine);
    const [items, last] = await Promise.all([outboxList(), metaGet("last_sync_at")]);
    setOutbox(items);
    setLastSync(last);
    if (typeof navigator === "undefined" || navigator.onLine) {
      try {
        setConflicts(await syncService.conflicts());
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          setError("Rota /api/v1/sync/conflicts retornou 404 — reinicie o backend Go para ativar as rotas da Fase 4.");
        }
      }
    }
  }, []);

  useEffect(() => {
    const id = window.setTimeout(() => {
      void loadState();
    }, 0);
    const onChange = () => void loadState();
    window.addEventListener("online", onChange);
    window.addEventListener("offline", onChange);
    window.addEventListener(SYNC_EVENT, onChange);
    return () => {
      window.clearTimeout(id);
      window.removeEventListener("online", onChange);
      window.removeEventListener("offline", onChange);
      window.removeEventListener(SYNC_EVENT, onChange);
    };
  }, [loadState]);

  async function handleSync() {
    setSyncing(true);
    setError(null);
    setFeedback(null);
    try {
      const res = await syncNow();
      setFeedback(
        `Sincronização concluída: ${res.synced} enviado(s), ${res.conflicts} conflito(s), ${res.errors} erro(s), ${res.pulledReports} RDO(s) em cache.`,
      );
      await loadState();
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else if (isNetworkError(err)) {
        setError("Sem conexão com o servidor. Seus dados locais foram preservados.");
      } else {
        setError(err instanceof Error ? err.message : "Erro inesperado ao sincronizar.");
      }
    } finally {
      setSyncing(false);
    }
  }

  async function handleResolve(conflictId: string, resolution: "keep_server" | "apply_client") {
    setResolving(true);
    setError(null);
    setFeedback(null);
    try {
      const resolved = await syncService.resolveConflict(conflictId, resolution);
      await outboxDelete(resolved.entity_id);
      notifySyncChanged();
      setFeedback(
        resolution === "apply_client"
          ? "Versão do dispositivo aplicada no servidor com sucesso."
          : "Versão do servidor mantida e conflito encerrado.",
      );
      await loadState();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao resolver conflito.");
    } finally {
      setResolving(false);
    }
  }

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Sincronização Offline & Conflitos</h1>
          <p>Fila persistente em IndexedDB — nenhum registro local é descartado sem confirmação do servidor.</p>
        </div>
        <button type="button" className="btn-primary" disabled={syncing || !online} onClick={() => void handleSync()}>
          {syncing ? "Sincronizando..." : "Sincronizar agora"}
        </button>
      </div>

      <div className="g k4">
        <div className={`card kpi ${online ? "ok" : "accent"}`}>
          <small>Conexão</small>
          <b>{online ? "Online" : "Offline"}</b>
          <i>{online ? "pronto para sincronizar" : "modo local ativo"}</i>
        </div>
        <div className="card kpi info">
          <small>Fila local (Outbox)</small>
          <b>{outbox.length}</b>
          <i>aguardando confirmação</i>
        </div>
        <div className="card kpi accent">
          <small>Conflitos abertos</small>
          <b>{conflicts.length}</b>
          <i>revisão humana obrigatória</i>
        </div>
        <div className="card kpi">
          <small>Última sincronização</small>
          <b style={{ fontSize: 16 }}>{lastSync ? new Date(lastSync).toLocaleTimeString("pt-BR") : "—"}</b>
          <i>{lastSync ? new Date(lastSync).toLocaleDateString("pt-BR") : "ainda não sincronizado"}</i>
        </div>
      </div>

      {feedback && <p role="status" className="alert alert-ok">{feedback}</p>}
      {error && <p role="alert" className="alert alert-err">{error}</p>}

      <section className="card" style={{ marginBottom: 16 }}>
        <h3 className="card-head">Fila local pendente (IndexedDB) <span>{outbox.length} itens</span></h3>
        {outbox.length === 0 ? (
          <div className="state">Nenhum RDO pendente de envio neste dispositivo.</div>
        ) : (
          <div className="tw">
            <table>
              <thead>
                <tr><th>RDO</th><th>Operação</th><th>Versão</th><th>Tentativas</th><th>Status</th><th>Detalhe</th></tr>
              </thead>
              <tbody>
                {outbox.map((item) => (
                  <tr key={item.id}>
                    <td className="id">{item.payload.report_number}</td>
                    <td>{item.operation}</td>
                    <td className="mono">v{item.payload.version}</td>
                    <td>{item.attempts}</td>
                    <td><span className={`badge ${item.status === "conflict" ? "blocked" : item.status === "error" ? "rejected" : "submitted"}`}>{item.status}</span></td>
                    <td style={{ color: "var(--mu)" }}>{item.last_error || "Aguardando envio"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <h2 className="section-title">Conflitos aguardando decisão ({conflicts.length})</h2>
      {conflicts.length === 0 ? (
        <div className="card state">Nenhum conflito pendente no servidor.</div>
      ) : (
        conflicts.map((c) => (
          <ConflictCard key={c.id} conflict={c} busy={resolving} onResolve={(id, r) => void handleResolve(id, r)} />
        ))
      )}
    </div>
  );
}
