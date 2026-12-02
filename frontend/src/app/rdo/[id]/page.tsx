"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import { RDO_STATUS_LABEL } from "@/components/rdo/RdoCard";
import { ApiError, useApi } from "@/lib/api";
import { rdoService } from "@/services/rdo";
import type { FieldReportStatus } from "@/types";

export default function RdoDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();
  const report = useApi(() => rdoService.getById(id));

  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const isAdmin = user?.role === "admin";
  const canWrite = isAdmin || Boolean(user?.permissions?.includes("rdo.write"));
  const canApprove = isAdmin || Boolean(user?.permissions?.includes("rdo.approve"));

  async function transition(nextStatus: FieldReportStatus) {
    if (!report.data) return;
    setBusy(true);
    setActionError(null);
    setFeedback(null);
    try {
      const updated = await rdoService.transitionStatus(report.data.id, {
        status: nextStatus,
        version: report.data.version,
        reason: reason.trim() || undefined,
      });
      setReason("");
      setFeedback(`Status atualizado para "${RDO_STATUS_LABEL[updated.status]}" (v${updated.version}).`);
      report.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao alterar status do RDO.");
    } finally {
      setBusy(false);
    }
  }

  if (report.loading) return <p>Carregando RDO...</p>;
  if (report.error || !report.data) {
    return (
      <section style={{ display: "grid", gap: 12 }}>
        <p role="alert">Erro ao carregar RDO: {report.error ?? "não encontrado"}</p>
        <Link href="/rdo" className="chip">← Voltar para RDOs</Link>
      </section>
    );
  }

  const rdo = report.data;
  const totalWorkers = (rdo.teams ?? []).reduce((sum, t) => sum + (t.workers_count ?? 0), 0);

  return (
    <section style={{ display: "grid", gap: 14 }}>
      <header style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12, flexWrap: "wrap" }}>
        <div>
          <Link href="/rdo" className="chip">← Voltar</Link>
          <h1 style={{ margin: "10px 0 4px" }}>{rdo.report_number} · v{rdo.version}</h1>
          <p style={{ margin: 0, opacity: 0.85 }}>
            Data: {rdo.report_date} {rdo.area ? `· ${rdo.area}` : ""} {rdo.weather_condition ? `· ${rdo.weather_condition}` : ""}
          </p>
        </div>
        <span className={`badge ${rdo.status}`}>{RDO_STATUS_LABEL[rdo.status]}</span>
      </header>

      {feedback && <div role="status" className="alert alert-ok">{feedback}</div>}
      {actionError && <div role="alert" className="alert alert-err">{actionError}</div>}

      <div className="glass" style={{ padding: 14, display: "grid", gap: 8 }}>
        <strong>Ações do fluxo</strong>
        {canApprove && rdo.status === "submitted" && (
          <input
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            placeholder="Motivo/observação para aprovação ou rejeição (opcional)"
            style={{ width: "100%" }}
          />
        )}
        <div className="form-actions">
          {canWrite && (rdo.status === "draft" || rdo.status === "rejected") && (
            <button type="button" className="btn-primary" disabled={busy} onClick={() => void transition("submitted")}>
              Enviar para aprovação
            </button>
          )}
          {canApprove && rdo.status === "submitted" && (
            <>
              <button type="button" className="btn-primary" disabled={busy} onClick={() => void transition("approved")}>
                Aprovar RDO
              </button>
              <button type="button" className="btn-danger" disabled={busy} onClick={() => void transition("rejected")}>
                Rejeitar RDO
              </button>
            </>
          )}
          {canApprove && rdo.status === "approved" && (
            <button type="button" className="btn-primary" disabled={busy} onClick={() => void transition("closed")}>
              Fechar RDO
            </button>
          )}
          {rdo.status === "closed" && <small style={{ opacity: 0.8 }}>RDO fechado e bloqueado para alterações.</small>}
        </div>
      </div>

      <div className="glass" style={{ padding: 14, display: "grid", gap: 6 }}>
        <strong>Resumo operacional</strong>
        <p style={{ margin: 0 }}>Turno: {rdo.shift_start || "—"} às {rdo.shift_end || "—"} · Efetivo total: {totalWorkers}</p>
        {rdo.general_notes && <p style={{ margin: 0 }}>Observações: {rdo.general_notes}</p>}
        {rdo.next_shift_instructions && <p style={{ margin: 0 }}>Próximo turno: {rdo.next_shift_instructions}</p>}
      </div>

      <div className="glass" style={{ padding: 14 }}>
        <strong>Ordens de Serviço ({rdo.work_orders?.length ?? 0})</strong>
        <ul>{(rdo.work_orders ?? []).map((w) => <li key={w.work_order_id}>{w.number} · {w.title}</li>)}</ul>
        <strong>Equipes ({rdo.teams?.length ?? 0})</strong>
        <ul>{(rdo.teams ?? []).map((t, i) => <li key={`${t.team_id}-${i}`}>{t.team_name ?? t.team_id} · {t.workers_count ?? 0} pessoas · {t.hours_worked ?? 0}h</li>)}</ul>
        <strong>Atividades ({rdo.activities?.length ?? 0})</strong>
        <ul>{(rdo.activities ?? []).map((a, i) => <li key={`${a.activity_id}-${i}`}>{a.activity_title ?? a.activity_id} · {a.actual_progress ?? 0}% ({a.status})</li>)}</ul>
        <strong>Ocorrências ({rdo.occurrences?.length ?? 0})</strong>
        <ul>{(rdo.occurrences ?? []).map((o, i) => <li key={i}>[{o.severity}] {o.title} ({o.occurrence_type}): {o.description}</li>)}</ul>
        {rdo.checklist && (
          <>
            <strong>Checklist ({rdo.checklist.answers.length} respostas)</strong>
            <ul>{rdo.checklist.answers.map((c) => <li key={c.checklist_item_id}>{c.description ?? c.checklist_item_id}: <b>{c.answer}</b></li>)}</ul>
          </>
        )}
      </div>
    </section>
  );
}
