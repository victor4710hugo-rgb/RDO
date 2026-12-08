"use client";

import { useState } from "react";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { formatIsoDate } from "@/lib/access";
import { averageProgress } from "@/lib/progress";
import { PRIORITY_LABEL, WORK_ORDER_STATUS_LABEL } from "@/lib/status-labels";
import type { Activity, WorkOrder } from "@/types";

interface WorkOrdersTableProps {
  orders: WorkOrder[];
  activities: Activity[];
  projectNames: Map<string, string>;
  loading: boolean;
  error: string | null;
  isHistory: boolean;
  canWrite: boolean;
  canReadProjects: boolean;
  canReadActivities: boolean;
  selectedId: string | null;
  onSelectAssignments: (wo: WorkOrder) => void;
  onEdit: (wo: WorkOrder) => void;
  onDelete: (wo: WorkOrder) => Promise<void>;
}

export function WorkOrdersTable({
  orders,
  activities,
  projectNames,
  loading,
  error,
  isHistory,
  canWrite,
  canReadProjects,
  canReadActivities,
  selectedId,
  onSelectAssignments,
  onEdit,
  onDelete,
}: WorkOrdersTableProps) {
  const [deletingId, setDeletingId] = useState<string | null>(null);

  return (
    <section className="card">
      <h3 className="card-head">
        {isHistory ? "Histórico de OS" : "Lista de OS"}{" "}
        <span>{orders.length} registros</span>
      </h3>
      <State
        loading={loading}
        error={error}
        empty={!loading && !error && orders.length === 0}
      />
      {orders.length > 0 && (
        <div className="tw">
          <table>
            <thead>
              <tr>
                <th>OS</th>
                <th>Título</th>
                {canReadProjects && <th>Projeto</th>}
                <th>Prior.</th>
                <th>Prazo</th>
                {canReadActivities && <th>Avanço</th>}
                <th>Status</th>
                <th>Ações</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((wo) => {
                const related = activities.filter((a) => a.work_order_id === wo.id);
                const actual = averageProgress(related);
                const planned = related.length
                  ? Math.round(
                      related.reduce((s, a) => s + a.planned_progress, 0) /
                        related.length,
                    )
                  : null;
                const isSelected = selectedId === wo.id;
                return (
                  <tr
                    key={wo.id}
                    style={
                      isSelected
                        ? { background: "rgba(59, 130, 246, 0.08)" }
                        : undefined
                    }
                  >
                    <td className="id">{wo.number}</td>
                    <td style={{ fontWeight: 500 }}>{wo.title}</td>
                    {canReadProjects && (
                      <td>{projectNames.get(wo.project_id) ?? wo.project_id}</td>
                    )}
                    <td>{PRIORITY_LABEL[wo.priority]}</td>
                    <td className="mono" style={{ color: "var(--mu)" }}>
                      {formatIsoDate(wo.planned_end_date)}
                    </td>
                    {canReadActivities && (
                      <td>
                        <ProgressBar actual={actual} planned={planned} />
                      </td>
                    )}
                    <td>
                      <span className={`badge ${wo.status}`}>
                        {WORK_ORDER_STATUS_LABEL[wo.status]}
                      </span>
                    </td>
                    <td>
                      {deletingId === wo.id ? (
                        <div className="form-actions">
                          <button
                            type="button"
                            className="btn-danger btn-sm"
                            onClick={() => {
                              setDeletingId(null);
                              void onDelete(wo);
                            }}
                          >
                            Confirmar
                          </button>
                          <button
                            type="button"
                            className="btn-ghost btn-sm"
                            onClick={() => setDeletingId(null)}
                          >
                            Cancelar
                          </button>
                        </div>
                      ) : (
                        <div className="form-actions">
                          <button
                            type="button"
                            className={
                              isSelected
                                ? "btn-primary btn-sm"
                                : "btn-secondary btn-sm"
                            }
                            onClick={() => onSelectAssignments(wo)}
                          >
                            Alocações
                          </button>
                          {canWrite && !isHistory && (
                            <>
                              <button
                                type="button"
                                className="btn-secondary btn-sm"
                                onClick={() => onEdit(wo)}
                              >
                                Editar
                              </button>
                              <button
                                type="button"
                                className="btn-danger btn-sm"
                                onClick={() => setDeletingId(wo.id)}
                              >
                                Excluir
                              </button>
                            </>
                          )}
                        </div>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
