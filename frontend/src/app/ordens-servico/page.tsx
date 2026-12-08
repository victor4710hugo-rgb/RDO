"use client";

import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import { AssignmentsPanel } from "@/components/operations/AssignmentsPanel";
import WorkOrderForm from "@/components/operations/WorkOrderForm";
import { OperationalViewTabs } from "@/components/operations/OperationalViewTabs";
import { WorkOrdersTable } from "@/components/operations/WorkOrdersTable";
import { hasPermission, isManagement } from "@/lib/access";
import { ApiError, useApi } from "@/lib/api";
import { WORK_ORDER_STATUS_LABEL } from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import { workforceService } from "@/services/workforce";
import type { WorkOrder, WorkOrderInput, WorkOrderStatus } from "@/types";
import type { OperationalView } from "@/types/assignment";

const ACTIVE_CHIPS: (WorkOrderStatus | "")[] = ["", "draft", "planned", "in_progress", "blocked"];
const HISTORY_CHIPS: (WorkOrderStatus | "")[] = ["", "completed", "cancelled"];

export default function WorkOrdersPage() {
  const { user } = useAuth();
  const manager = isManagement(user);
  const isUnlinked = Boolean(user) && !manager && user?.visibility_scope === "none";
  const canWrite = hasPermission(user, "work_orders.write");
  const canReadProjects = hasPermission(user, "projects.read");
  const canReadActivities = hasPermission(user, "activities.read");
  const canReadTeams = hasPermission(user, "rdo.read");

  const [view, setView] = useState<OperationalView>("active");
  const projects = useApi(operationsService.projects, canReadProjects);
  const workOrders = useApi(() => operationsService.workOrders(view));
  const activities = useApi(() => operationsService.activities(view), canReadActivities);
  const [selected, setSelected] = useState<WorkOrder | null>(null);
  const workers = useApi(() => workforceService.listWorkers(), Boolean(selected) && canWrite && canReadProjects);
  const teams = useApi(() => workforceService.listTeams(), Boolean(selected) && canWrite && canReadTeams);

  const [projectFilter, setProjectFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<WorkOrderStatus | "">("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<WorkOrder | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const projectNames = useMemo(() => new Map((projects.data ?? []).map((p) => [p.id, p.name])), [projects.data]);

  const byProject = (workOrders.data ?? []).filter((wo) => !projectFilter || wo.project_id === projectFilter);
  const visibleOrders = byProject.filter((wo) => !statusFilter || wo.status === statusFilter);
  const isHistory = view === "history";
  const chips = isHistory ? HISTORY_CHIPS : ACTIVE_CHIPS;
  function switchView(next: OperationalView) {
    if (next === view) return;
    setView(next); setStatusFilter(""); setFormOpen(false); setEditing(null); setSelected(null);
    workOrders.reload();
    if (canReadActivities) activities.reload();
  }
  function openForm(target: WorkOrder | null) {
    setSelected(null); setEditing(target); setActionError(null); setFeedback(null); setFormOpen(true);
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
        {canWrite && !isHistory && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Nova OS
          </button>
        )}
      </div>

      <OperationalViewTabs view={view} activeLabel="OS Ativas" historyLabel="Histórico Concluído" onChange={switchView} />
      {isUnlinked && <div className="alert" style={{ marginBottom: 12 }}>Sua conta ainda não possui matrícula <span className="mono">PES-XXXX</span> vinculada.</div>}

      {canReadProjects && <div className="fl">
        <select value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)} style={{ minWidth: 240 }}>
          <option value="">Todos os projetos</option>
          {(projects.data ?? []).map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
      </div>}

      <div className="chips">
        {chips.map((st) => {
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

      {formOpen && !isHistory && (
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

      {selected && (
        <AssignmentsPanel
          key={`work_order:${selected.id}`}
          targetType="work_order"
          targetId={selected.id}
          targetLabel={`${selected.number} · ${selected.title}`}
          targetStatus={selected.status}
          canWrite={canWrite && !isHistory}
          canReadTeams={canReadTeams}
          catalogError={workers.error ?? teams.error ?? null}
          workers={workers.data ?? []}
          teams={teams.data ?? []}
          onClose={() => setSelected(null)}
        />
      )}

      <WorkOrdersTable
        orders={visibleOrders}
        activities={activities.data ?? []}
        projectNames={projectNames}
        loading={workOrders.loading}
        error={workOrders.error}
        isHistory={isHistory}
        canWrite={canWrite}
        canReadProjects={canReadProjects}
        canReadActivities={canReadActivities}
        selectedId={selected?.id ?? null}
        onSelectAssignments={(wo) => { setFormOpen(false); setSelected(wo); }}
        onEdit={openForm}
        onDelete={handleDelete}
      />
    </div>
  );
}
