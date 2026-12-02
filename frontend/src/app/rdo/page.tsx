"use client";

import { useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import { RdoForm } from "@/components/rdo/RdoForm";
import { RdoPreviewPanel } from "@/components/rdo/RdoPreviewPanel";
import { RdoTable } from "@/components/rdo/RdoTable";
import { ApiError, useApi } from "@/lib/api";
import { outboxList } from "@/lib/offline-db";
import { FIELD_REPORT_STATUS_LABEL } from "@/lib/status-labels";
import { SYNC_EVENT } from "@/lib/sync-engine";
import { operationsService } from "@/services/operations";
import { rdoService } from "@/services/rdo";
import type { FieldReport, FieldReportStatus, OutboxEntry } from "@/types";

const RDO_CHIPS: (FieldReportStatus | "")[] = ["", "draft", "submitted", "approved", "rejected", "closed"];

function outboxToReport(o: OutboxEntry): FieldReport {
  return { ...o.payload, status: o.payload.status ?? "draft", created_at: o.updated_at, updated_at: o.updated_at };
}

function computeNextReportNumber(projectId: string, reports: FieldReport[]): string {
  let maxNum = 0;
  for (const r of reports) {
    if (r.project_id !== projectId) continue;
    const match = r.report_number.match(/(\d+)$/);
    if (match) {
      const value = Number.parseInt(match[1], 10);
      if (value > maxNum) maxNum = value;
    }
  }
  return `RDO-${String(maxNum + 1).padStart(3, "0")}`;
}

export default function RdoPage() {
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || Boolean(user?.permissions?.includes("rdo.write"));

  const projects = useApi(operationsService.projects);
  const workOrders = useApi(operationsService.workOrders);
  const activities = useApi(operationsService.activities);
  const teams = useApi(rdoService.teams);
  const templates = useApi(rdoService.checklistTemplates);
  const reports = useApi(rdoService.list);

  const [projectId, setProjectId] = useState("");
  const [statusFilter, setStatusFilter] = useState<FieldReportStatus | "">("");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [editingReport, setEditingReport] = useState<FieldReport | null>(null);
  const [formKey, setFormKey] = useState(0);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [outbox, setOutbox] = useState<OutboxEntry[]>([]);

  useEffect(() => {
    const refresh = () => { outboxList().then(setOutbox).catch(() => {}); };
    refresh();
    window.addEventListener(SYNC_EVENT, refresh);
    return () => window.removeEventListener(SYNC_EVENT, refresh);
  }, []);

  const projectList = useMemo(() => projects.data ?? [], [projects.data]);
  const outboxIds = useMemo(() => new Set(outbox.map((o) => o.id)), [outbox]);
  const reportList = useMemo(() => {
    const localReports = outbox.map(outboxToReport);
    const serverOnly = (reports.data ?? []).filter((r) => !outboxIds.has(r.id));
    return [...localReports, ...serverOnly];
  }, [outbox, outboxIds, reports.data]);

  const visibleReports = reportList.filter((r) => !statusFilter || r.status === statusFilter);
  const activeReport = visibleReports.find((r) => r.id === selectedId) ?? visibleReports[0] ?? null;
  const selectedProjectId = editingReport?.project_id || projectId || projectList[0]?.id || "";
  const safetyTemplate = useMemo(
    () => (templates.data ?? []).find((t) => t.category === "safety") ?? templates.data?.[0] ?? null,
    [templates.data],
  );
  const projectNames = useMemo(() => new Map(projectList.map((p) => [p.id, p.name])), [projectList]);
  const suggestedNumber = useMemo(() => computeNextReportNumber(selectedProjectId, reportList), [selectedProjectId, reportList]);

  async function handleStartEdit(reportId: string) {
    setLoadError(null);
    setFeedback(null);
    const localEntry = outbox.find((o) => o.id === reportId);
    if (localEntry) {
      setEditingReport(outboxToReport(localEntry));
      setFormOpen(true);
      setFormKey((k) => k + 1);
      window.scrollTo({ top: 0, behavior: "smooth" });
      return;
    }
    try {
      const full = await rdoService.getById(reportId);
      setEditingReport(full);
      setFormOpen(true);
      setFormKey((k) => k + 1);
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Erro ao carregar RDO para edição.");
    }
  }

  function handleSaved(message: string) {
    setFeedback(message);
    setEditingReport(null);
    setFormOpen(false);
    setFormKey((k) => k + 1);
    reports.reload();
  }

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Relatórios Diários de Obra (RDO)</h1>
          <p>Registro diário de efetivo, clima, atividades, ocorrências, checklist e aprovação.</p>
        </div>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => { setEditingReport(null); setFormOpen(true); setFormKey((k) => k + 1); }}>
            + Novo RDO
          </button>
        )}
      </div>

      {loadError && <p role="alert" className="alert alert-err">{loadError}</p>}
      {feedback && <p role="status" className="alert alert-ok">{feedback}</p>}

      {formOpen && (
        <RdoForm
          key={`${editingReport?.id ?? "new"}-${formKey}`}
          editingReport={editingReport}
          projects={projectList}
          workOrders={workOrders.data ?? []}
          activities={activities.data ?? []}
          teamsCatalog={teams.data ?? []}
          checklistTemplate={safetyTemplate}
          selectedProjectId={selectedProjectId}
          suggestedNumber={suggestedNumber}
          onProjectChange={setProjectId}
          onCancelEdit={() => { setEditingReport(null); setFormOpen(false); }}
          onSaved={handleSaved}
        />
      )}

      <div className="chips">
        {RDO_CHIPS.map((st) => {
          const count = st === "" ? reportList.length : reportList.filter((r) => r.status === st).length;
          return (
            <button key={st || "all"} type="button" className={`chip${statusFilter === st ? " on" : ""}`} onClick={() => setStatusFilter(st)}>
              {st === "" ? "Todos" : FIELD_REPORT_STATUS_LABEL[st]} · {count}
            </button>
          );
        })}
      </div>

      <div className="g c12">
        <RdoTable
          reports={visibleReports}
          loading={reports.loading && reportList.length === 0}
          error={reportList.length === 0 ? reports.error : null}
          activeId={activeReport?.id}
          outboxIds={outboxIds}
          projectNames={projectNames}
          onSelect={setSelectedId}
        />
        <RdoPreviewPanel
          report={activeReport}
          projectName={activeReport ? projectNames.get(activeReport.project_id) : undefined}
          onEdit={(id) => void handleStartEdit(id)}
        />
      </div>
    </div>
  );
}
