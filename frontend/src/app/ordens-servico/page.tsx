"use client";

import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import WorkOrderForm from "@/components/operations/WorkOrderForm";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { ApiError, useApi } from "@/lib/api";
import { averageProgress } from "@/lib/progress";
import { PRIORITY_LABEL, WORK_ORDER_STATUS_LABEL } from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import type { WorkOrder, WorkOrderInput, WorkOrderStatus } from "@/types";

const STATUS_CHIPS: (WorkOrderStatus | "")[] = ["", "in_progress", "planned", "blocked", "completed"];

export default function WorkOrdersPage() {
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || Boolean(user?.permissions?.includes("work_orders.write"));

  const projects = useApi(operationsService.projects);
  const workOrders = useApi(operationsService.workOrders);
  const activities = useApi(operationsService.activities);

  const [projectFilter, setProjectFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<WorkOrderStatus | "">("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<WorkOrder | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const projectNames = useMemo(
    () => new Map((projects.data ?? []).map((p) => [p.id, p.name])),
    [projects.data],
  );

  const byProject = (workOrders.data ?? []).filter((wo) => !projectFilter || wo.project_id === projectFilter);
  const visibleOrders = byProject.filter((wo) => !statusFilter || wo.status === statusFilter);

  function openForm(target: WorkOrder | null) {
    setEditing(target);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  async function handleSave(input: WorkOrderInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      if (editing) {
        await operationsService.updateWorkOrder(editing.id, input);
        setFeedback(`OS ${input.number} atualizada.`);
      } else {
        await operationsService.createWorkOrder(input);
        setFeedback(`OS ${input.number} criada.`);
      }
      setFormOpen(false);
      setEditing(null);
      workOrders.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao salvar OS.");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(target: WorkOrder) {
    if (!window.confirm(`Deseja excluir a OS "${target.number} · ${target.title}"?`)) return;
    setActionError(null);
    setFeedback(null);
    try {
      await operationsService.deleteWorkOrder(target.id);
      setFeedback(`OS ${target.number} excluída.`);
      workOrders.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao excluir OS.");
    }
  }

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Ordens de Serviço</h1>
          <p>Acompanhamento de escopo, prioridade, prazo e avanço consolidado.</p>
        </div>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Nova OS
          </button>
        )}
      </div>

      <div className="fl">
        <select value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)} style={{ minWidth: 240 }}>
          <option value="">Todos os projetos</option>
          {(projects.data ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
      </div>

      <div className="chips">
        {STATUS_CHIPS.map((st) => {
          const count = st === "" ? byProject.length : byProject.filter((o) => o.status === st).length;
          const label = st === "" ? "Todas" : WORK_ORDER_STATUS_LABEL[st];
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
        <WorkOrderForm
          key={editing?.id ?? "new"}
          projects={projects.data ?? []}
          editing={editing}
          submitting={submitting}
          error={actionError}
          onSave={handleSave}
          onCancel={() => { setFormOpen(false); setEditing(null); }}
        />
      )}

      <section className="card">
        <h3 className="card-head">Lista de OS <span>{visibleOrders.length} registros</span></h3>
        <State loading={workOrders.loading} error={workOrders.error} empty={!workOrders.loading && !workOrders.error && visibleOrders.length === 0} />
        {visibleOrders.length > 0 && (
          <div className="tw">
            <table>
              <thead>
                <tr>
                  <th>OS</th>
                  <th>Título</th>
                  <th>Projeto</th>
                  <th>Prior.</th>
                  <th>Prazo</th>
                  <th>Avanço</th>
                  <th>Status</th>
                  {canWrite && <th>Ações</th>}
                </tr>
              </thead>
              <tbody>
                {visibleOrders.map((wo) => {
                  const related = (activities.data ?? []).filter((a) => a.work_order_id === wo.id);
                  const actual = averageProgress(related);
                  const planned = related.length ? Math.round(related.reduce((s, a) => s + a.planned_progress, 0) / related.length) : null;
                  return (
                    <tr key={wo.id}>
                      <td className="id">{wo.number}</td>
                      <td style={{ fontWeight: 500 }}>{wo.title}</td>
                      <td>{projectNames.get(wo.project_id) ?? wo.project_id}</td>
                      <td>{PRIORITY_LABEL[wo.priority]}</td>
                      <td className="mono" style={{ color: "var(--mu)" }}>{wo.planned_end_date || "—"}</td>
                      <td><ProgressBar actual={actual} planned={planned} /></td>
                      <td><span className={`badge ${wo.status}`}>{WORK_ORDER_STATUS_LABEL[wo.status]}</span></td>
                      {canWrite && (
                        <td>
                          <div className="form-actions">
                            <button type="button" className="btn-secondary btn-sm" onClick={() => openForm(wo)}>Editar</button>
                            <button type="button" className="btn-danger btn-sm" onClick={() => void handleDelete(wo)}>Excluir</button>
                          </div>
                        </td>
                      )}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
