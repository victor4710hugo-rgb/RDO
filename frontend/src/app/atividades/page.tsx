"use client";

import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import ActivityForm from "@/components/operations/ActivityForm";
import { ActivitiesTable } from "@/components/operations/ActivitiesTable";
import { AssignmentsPanel } from "@/components/operations/AssignmentsPanel";
import { OperationalViewTabs } from "@/components/operations/OperationalViewTabs";
import { hasPermission, isManagement } from "@/lib/access";
import { ApiError, useApi } from "@/lib/api";
import { ACTIVITY_STATUS_LABEL } from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import { workforceService } from "@/services/workforce";
import type { Activity, ActivityInput, ActivityStatus } from "@/types";
import type { OperationalView } from "@/types/assignment";

const ACTIVE_CHIPS: (ActivityStatus | "")[] = ["", "pending", "in_progress", "blocked"];
const HISTORY_CHIPS: (ActivityStatus | "")[] = ["", "done", "cancelled"];

export default function ActivitiesPage() {
  const { user } = useAuth();
  const manager = isManagement(user);
  const isUnlinked = Boolean(user) && !manager && user?.visibility_scope === "none";
  const canWrite = hasPermission(user, "activities.write");
  const canReadWorkOrders = hasPermission(user, "work_orders.read") && user?.visibility_scope !== "activity";
  const canReadTeams = hasPermission(user, "rdo.read");

  const [view, setView] = useState<OperationalView>("active");
  const workOrders = useApi(() => operationsService.workOrders(view), canReadWorkOrders);
  const activities = useApi(() => operationsService.activities(view));
  const [selected, setSelected] = useState<Activity | null>(null);
  const workers = useApi(() => workforceService.listWorkers(), Boolean(selected) && canWrite);
  const teams = useApi(() => workforceService.listTeams(), Boolean(selected) && canWrite && canReadTeams);

  const [woFilter, setWoFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<ActivityStatus | "">("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Activity | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const woById = useMemo(() => new Map((workOrders.data ?? []).map((w) => [w.id, w])), [workOrders.data]);

  const byWo = (activities.data ?? []).filter((a) => !woFilter || a.work_order_id === woFilter);
  const visible = byWo.filter((a) => !statusFilter || a.status === statusFilter);
  const isHistory = view === "history";
  const chips = isHistory ? HISTORY_CHIPS : ACTIVE_CHIPS;
  function switchView(next: OperationalView) {
    if (next === view) return;
    setView(next);
    setStatusFilter("");
    setFormOpen(false);
    setEditing(null);
    setSelected(null);
    activities.reload();
    if (canReadWorkOrders) workOrders.reload();
  }

  function openForm(target: Activity | null) {
    setSelected(null);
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
        {canWrite && !isHistory && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Nova atividade
          </button>
        )}
      </div>

      <OperationalViewTabs view={view} activeLabel="Atividades Ativas" historyLabel="Meu Histórico" onChange={switchView} />
      {isUnlinked && <div className="alert" style={{ marginBottom: 12 }}>Sua conta ainda não possui matrícula <span className="mono">PES-XXXX</span> vinculada.</div>}

      {canReadWorkOrders && <div className="fl">
        <select value={woFilter} onChange={(e) => setWoFilter(e.target.value)} style={{ minWidth: 260 }}>
          <option value="">Todas as Ordens de Serviço</option>
          {(workOrders.data ?? []).map((wo) => (
            <option key={wo.id} value={wo.id}>{wo.number} · {wo.title}</option>
          ))}
        </select>
      </div>}

      <div className="chips">
        {chips.map((st) => {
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

      {formOpen && !isHistory && (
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

      {selected && (
        <AssignmentsPanel
          key={`activity:${selected.id}`}
          targetType="activity"
          targetId={selected.id}
          targetLabel={selected.title}
          targetStatus={selected.status}
          canWrite={canWrite && !isHistory}
          canReadTeams={canReadTeams}
          catalogError={workers.error ?? teams.error ?? null}
          workers={workers.data ?? []}
          teams={teams.data ?? []}
          onClose={() => setSelected(null)}
        />
      )}

      <ActivitiesTable
        activities={visible}
        woById={woById}
        loading={activities.loading}
        error={activities.error}
        isHistory={isHistory}
        canWrite={canWrite}
        canReadWorkOrders={canReadWorkOrders}
        selectedId={selected?.id ?? null}
        onSelectAssignments={(act) => { setFormOpen(false); setSelected(act); }}
        onEdit={openForm}
        onDelete={handleDelete}
      />
    </div>
  );
}
