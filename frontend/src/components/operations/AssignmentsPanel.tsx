"use client";

import { useState } from "react";
import { AssignmentForm } from "@/components/operations/AssignmentForm";
import { State } from "@/components/State";
import { formatIsoDate } from "@/lib/access";
import { ApiError, useApi } from "@/lib/api";
import { assignmentsService } from "@/services/assignments";
import type {
  Assignment,
  AssignmentRole,
  AssignmentTargetType,
} from "@/types/assignment";
import type { Worker, WorkforceTeam } from "@/types/workforce";

interface AssignmentsPanelProps {
  targetType: AssignmentTargetType;
  targetId: string;
  targetLabel: string;
  targetStatus: string;
  canWrite: boolean;
  canReadTeams?: boolean;
  catalogError?: string | null;
  workers: Worker[];
  teams: WorkforceTeam[];
  onClose: () => void;
}

const ROLE_LABEL: Record<AssignmentRole, string> = {
  executor: "Executor",
  leader: "Líder",
  co_leader: "Colíder",
  inspector: "Fiscal",
};

export function AssignmentsPanel({
  targetType,
  targetId,
  targetLabel,
  targetStatus,
  canWrite,
  canReadTeams = true,
  catalogError = null,
  workers,
  teams,
  onClose,
}: AssignmentsPanelProps) {
  const assignments = useApi(() => assignmentsService.list(targetType, targetId));
  const isClosed = ["done", "completed", "cancelled"].includes(targetStatus);
  const allowMutation = canWrite && !isClosed;
  const [extendingId, setExtendingId] = useState<string | null>(null);
  const [extendDate, setExtendDate] = useState("");
  const [closingId, setClosingId] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function extend(item: Assignment, endDate: string | null) {
    if (endDate && item.start_date && endDate < item.start_date) {
      setError("A nova data de término não pode ser anterior ao início da alocação.");
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await assignmentsService.extend(targetType, targetId, item.id, endDate);
      setExtendingId(null);
      setFeedback(endDate ? `Prazo prorrogado até ${formatIsoDate(endDate)}.` : "Vínculo alterado para contínuo.");
      assignments.reload();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao prorrogar prazo.");
    } finally {
      setSubmitting(false);
    }
  }

  async function closeAssignment(item: Assignment) {
    const label = item.worker_name ? `${item.order_number} · ${item.worker_name}` : item.team_name || "vínculo";
    setSubmitting(true);
    setError(null);
    try {
      await assignmentsService.close(targetType, targetId, item.id);
      setClosingId(null);
      setFeedback(`Vínculo de ${label} encerrado e preservado no histórico.`);
      assignments.reload();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao encerrar alocação.");
    } finally {
      setSubmitting(false);
    }
  }

  const list = assignments.data ?? [];
  return (
    <section className="card" style={{ marginBottom: 16 }}>
      <h3 className="card-head">Alocações e Liderança · {targetLabel}
        <button type="button" className="btn-ghost btn-sm" onClick={onClose}>Fechar</button>
      </h3>
      <div className="pad" style={{ display: "grid", gap: 14 }}>
        {isClosed && <div className="alert">Registro concluído/cancelado: histórico somente leitura.</div>}
        {feedback && <div role="status" className="alert alert-ok">{feedback}</div>}
        {error && <div role="alert" className="alert alert-err">{error}</div>}
        {allowMutation && (
          <AssignmentForm
            targetType={targetType}
            targetId={targetId}
            workers={workers}
            teams={teams}
            existingAssignments={list}
            canReadTeams={canReadTeams}
            catalogError={catalogError}
            onSaved={() => {
              setFeedback("Alocação registrada com sucesso.");
              assignments.reload();
            }}
          />
        )}
        <State loading={assignments.loading} error={assignments.error} empty={!assignments.loading && !assignments.error && list.length === 0} />
        {list.length > 0 && (
          <div className="tw">
            <table>
              <thead><tr><th>Responsável</th><th>Papel</th><th>Vigência</th><th>Situação</th>{allowMutation && <th>Ações</th>}</tr></thead>
              <tbody>
                {list.map((item) => (
                  <tr key={item.id}>
                    <td>{item.worker_id ? <><span className="mono" style={{ fontWeight: 600 }}>{item.order_number}</span> · {item.worker_name}</> : <><span className="badge">Equipe</span> {item.team_name}</>}</td>
                    <td><span className="badge">{ROLE_LABEL[item.assignment_role]}</span></td>
                    <td className="mono" style={{ fontSize: 12.5 }}>{formatIsoDate(item.start_date)} → {item.end_date ? formatIsoDate(item.end_date) : "Contínuo"}</td>
                    <td><span className={`badge ${item.is_active ? "ok" : ""}`}>{item.is_active ? "Vigente" : "Histórico"}</span></td>
                    {allowMutation && (
                      <td>
                        {extendingId === item.id ? (
                          <div className="form-actions">
                            <input type="date" min={item.start_date ?? undefined} value={extendDate} onChange={(event) => setExtendDate(event.target.value)} aria-label="Nova data de término" />
                            <button type="button" className="btn-primary btn-sm" disabled={submitting || !extendDate} onClick={() => void extend(item, extendDate)}>Salvar prazo</button>
                            <button type="button" className="btn-secondary btn-sm" disabled={submitting} onClick={() => void extend(item, null)}>Sem prazo</button>
                            <button type="button" className="btn-ghost btn-sm" onClick={() => { setError(null); setExtendingId(null); }}>Cancelar</button>
                          </div>
                        ) : closingId === item.id ? (
                          <div className="form-actions">
                            <button type="button" className="btn-danger btn-sm" disabled={submitting} onClick={() => void closeAssignment(item)}>Confirmar encerramento</button>
                            <button type="button" className="btn-ghost btn-sm" disabled={submitting} onClick={() => { setError(null); setClosingId(null); }}>Cancelar</button>
                          </div>
                        ) : (
                          <div className="form-actions">
                            <button type="button" className="btn-secondary btn-sm" disabled={submitting} onClick={() => { setError(null); setClosingId(null); setExtendingId(item.id); setExtendDate(item.end_date ?? ""); }}>Estender prazo</button>
                            {item.is_active && <button type="button" className="btn-ghost btn-sm" disabled={submitting} onClick={() => { setError(null); setExtendingId(null); setClosingId(item.id); }}>Encerrar</button>}
                          </div>
                        )}
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </section>
  );
}
