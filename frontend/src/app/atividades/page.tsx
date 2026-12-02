"use client";

import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import ActivityForm from "@/components/operations/ActivityForm";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { ApiError, useApi } from "@/lib/api";
import { ACTIVITY_STATUS_LABEL, PRIORITY_LABEL } from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import type { Activity, ActivityInput, ActivityStatus } from "@/types";

const ACT_CHIPS: (ActivityStatus | "")[] = ["", "in_progress", "pending", "blocked", "done"];

export default function ActivitiesPage() {
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || Boolean(user?.permissions?.includes("activities.write"));

  const workOrders = useApi(operationsService.workOrders);
  const activities = useApi(operationsService.activities);

  const [woFilter, setWoFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<ActivityStatus | "">("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Activity | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const woById = useMemo(
    () => new Map((workOrders.data ?? []).map((w) => [w.id, w])),
    [workOrders.data],
  );

  const byWo = (activities.data ?? []).filter((a) => !woFilter || a.work_order_id === woFilter);
  const visible = byWo.filter((a) => !statusFilter || a.status === statusFilter);

  function openForm(target: Activity | null) {
    setEditing(target);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  async function handleSave(input: ActivityInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      if (editing) {
        await operationsService.updateActivity(editing.id, input);
        setFeedback(`Atividade "${input.title}" atualizada.`);
      } else {
        await operationsService.createActivity(input);
        setFeedback(`Atividade "${input.title}" criada.`);
      }
      setFormOpen(false);
      setEditing(null);
      activities.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao salvar atividade.");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(target: Activity) {
    if (!window.confirm(`Deseja excluir a atividade "${target.title}"?`)) return;
    setActionError(null);
    setFeedback(null);
    try {
      await operationsService.deleteActivity(target.id);
      setFeedback(`Atividade "${target.title}" excluída.`);
      activities.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao excluir atividade.");
    }
  }

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Atividades</h1>
          <p>Execução diária por frente de trabalho e comparação real × previsto.</p>
        </div>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Nova atividade
          </button>
        )}
      </div>

      <div className="fl">
        <select value={woFilter} onChange={(e) => setWoFilter(e.target.value)} style={{ minWidth: 260 }}>
          <option value="">Todas as Ordens de Serviço</option>
          {(workOrders.data ?? []).map((wo) => (
            <option key={wo.id} value={wo.id}>{wo.number} · {wo.title}</option>
          ))}
        </select>
      </div>

      <div className="chips">
        {ACT_CHIPS.map((st) => {
          const count = st === "" ? byWo.length : byWo.filter((a) => a.status === st).length;
          const label = st === "" ? "Todas" : ACTIVITY_STATUS_LABEL[st];
          return (
            <button key={st || "all"} type="button" className={`chip${statusFilter === st ? " on" : ""}`} onClick={() => setStatusFilter(st)}>
              {label} · {count}
            </button>
          );
        })}
      </div>

      {feedback && <p role="status" className="alert alert-ok">{feedback}</p>}
      {!formOpen && actionError && <p role="alert" className="alert alert-err">{actionError}</p>}

      {formOpen && (
        <ActivityForm
          key={editing?.id ?? "new"}
          workOrders={workOrders.data ?? []}
          editing={editing}
          submitting={submitting}
          error={actionError}
          onSave={handleSave}
          onCancel={() => { setFormOpen(false); setEditing(null); }}
        />
      )}

      <section className="card">
        <h3 className="card-head">Lista de atividades <span>{visible.length} itens</span></h3>
        <State loading={activities.loading} error={activities.error} empty={!activities.loading && !activities.error && visible.length === 0} />
        {visible.length > 0 && (
          <div className="tw">
            <table>
              <thead>
                <tr>
                  <th>Atividade</th>
                  <th>OS</th>
                  <th>Prior.</th>
                  <th>Avanço (marca = previsto)</th>
                  <th>Status</th>
                  {canWrite && <th>Ações</th>}
                </tr>
              </thead>
              <tbody>
                {visible.map((act) => (
                  <tr key={act.id}>
                    <td style={{ fontWeight: 500 }}>{act.title}</td>
                    <td className="id">{woById.get(act.work_order_id)?.number ?? "—"}</td>
                    <td>{PRIORITY_LABEL[act.priority]}</td>
                    <td><ProgressBar actual={act.actual_progress} planned={act.planned_progress} /></td>
                    <td><span className={`badge ${act.status}`}>{ACTIVITY_STATUS_LABEL[act.status]}</span></td>
                    {canWrite && (
                      <td>
                        <div className="form-actions">
                          <button type="button" className="btn-secondary btn-sm" onClick={() => openForm(act)}>Editar</button>
                          <button type="button" className="btn-danger btn-sm" onClick={() => void handleDelete(act)}>Excluir</button>
                        </div>
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
