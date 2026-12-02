"use client";

import type {
  Activity,
  FieldReportActivity,
  FieldReportWorkOrder,
  ReportActivityStatus,
  WorkOrder,
} from "@/types";

interface Props {
  workOrders: WorkOrder[];
  activities: Activity[];
  selectedWorkOrders: FieldReportWorkOrder[];
  selectedActivities: FieldReportActivity[];
  onToggleWorkOrder: (woId: string) => void;
  onUpdateActivity: (actId: string, patch: Partial<FieldReportActivity>) => void;
}

export function RdoWorkOrdersSection({
  workOrders,
  activities,
  selectedWorkOrders,
  selectedActivities,
  onToggleWorkOrder,
  onUpdateActivity,
}: Props) {
  const selectedWoIds = new Set(selectedWorkOrders.map((w) => w.work_order_id));
  const eligibleActivities = activities.filter((a) => selectedWoIds.has(a.work_order_id));
  const actMap = new Map(selectedActivities.map((a) => [a.activity_id, a]));

  return (
    <fieldset style={{ border: "1px solid var(--bd)", borderRadius: 8, padding: 12, margin: "12px 0" }}>
      <legend style={{ fontWeight: 600, padding: "0 6px" }}>Ordens de Serviço e Atividades</legend>

      {workOrders.length === 0 ? (
        <small style={{ opacity: 0.75 }}>Nenhuma OS vinculada a este projeto.</small>
      ) : (
        <div style={{ display: "grid", gap: 6, marginBottom: 10 }}>
          {workOrders.map((wo) => (
            <label key={wo.id} style={{ display: "flex", alignItems: "center", gap: 8, cursor: "pointer" }}>
              <input
                type="checkbox"
                checked={selectedWoIds.has(wo.id)}
                onChange={() => onToggleWorkOrder(wo.id)}
              />
              <span>
                <b>{wo.number}</b> · {wo.title}
              </span>
            </label>
          ))}
        </div>
      )}

      {eligibleActivities.length > 0 && (
        <div style={{ display: "grid", gap: 8, borderTop: "1px solid var(--bd)", paddingTop: 10 }}>
          <strong style={{ fontSize: "0.9rem" }}>Avanço das atividades</strong>
          {eligibleActivities.map((act) => {
            const entry = actMap.get(act.id);
            const progress = entry?.actual_progress ?? Math.round(act.actual_progress);
            const status = entry?.status ?? "in_progress";
            return (
              <div key={act.id} style={{ display: "grid", gap: 6, gridTemplateColumns: "1fr 90px 130px", alignItems: "center" }}>
                <span>{act.title}</span>
                <input
                  type="number"
                  min={0}
                  max={100}
                  value={progress}
                  aria-label={`Avanço ${act.title}`}
                  onChange={(e) =>
                    onUpdateActivity(act.id, {
                      actual_progress: Math.max(0, Math.min(100, Number(e.target.value) || 0)),
                      status,
                    })
                  }
                  style={{ padding: 6 }}
                />
                <select
                  value={status}
                  onChange={(e) =>
                    onUpdateActivity(act.id, {
                      actual_progress: progress,
                      status: e.target.value as ReportActivityStatus,
                    })
                  }
                  style={{ padding: 6 }}
                >
                  <option value="not_started">Não iniciada</option>
                  <option value="in_progress">Em andamento</option>
                  <option value="blocked">Bloqueada</option>
                  <option value="completed">Concluída</option>
                </select>
              </div>
            );
          })}
        </div>
      )}
    </fieldset>
  );
}
