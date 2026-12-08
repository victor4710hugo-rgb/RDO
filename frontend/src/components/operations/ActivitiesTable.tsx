"use client";

import { useState } from "react";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { formatIsoDate } from "@/lib/access";
import { ACTIVITY_STATUS_LABEL, PRIORITY_LABEL } from "@/lib/status-labels";
import type { Activity, WorkOrder } from "@/types";

interface ActivitiesTableProps {
  activities: Activity[];
  woById: Map<string, WorkOrder>;
  loading: boolean;
  error: string | null;
  isHistory: boolean;
  canWrite: boolean;
  canReadWorkOrders: boolean;
  selectedId: string | null;
  onSelectAssignments: (act: Activity) => void;
  onEdit: (act: Activity) => void;
  onDelete: (act: Activity) => Promise<void>;
}

export function ActivitiesTable({
  activities,
  woById,
  loading,
  error,
  isHistory,
  canWrite,
  canReadWorkOrders,
  selectedId,
  onSelectAssignments,
  onEdit,
  onDelete,
}: ActivitiesTableProps) {
  const [deletingId, setDeletingId] = useState<string | null>(null);

  return (
    <section className="card">
      <h3 className="card-head">
        {isHistory ? "Histórico de atividades" : "Lista de atividades"}{" "}
        <span>{activities.length} itens</span>
      </h3>
      <State
        loading={loading}
        error={error}
        empty={!loading && !error && activities.length === 0}
      />
      {activities.length > 0 && (
        <div className="tw">
          <table>
            <thead>
              <tr>
                <th>Atividade</th>
                {canReadWorkOrders && <th>OS</th>}
                <th>Prior.</th>
                <th>Avanço (marca = previsto)</th>
                <th>Status</th>
                <th>Prazo</th>
                <th>Ações</th>
              </tr>
            </thead>
            <tbody>
              {activities.map((act) => {
                const isSelected = selectedId === act.id;
                return (
                  <tr
                    key={act.id}
                    style={
                      isSelected
                        ? { background: "rgba(59, 130, 246, 0.08)" }
                        : undefined
                    }
                  >
                    <td style={{ fontWeight: 500 }}>{act.title}</td>
                    {canReadWorkOrders && (
                      <td className="id">
                        {woById.get(act.work_order_id)?.number ?? "—"}
                      </td>
                    )}
                    <td>{PRIORITY_LABEL[act.priority]}</td>
                    <td>
                      <ProgressBar
                        actual={act.actual_progress}
                        planned={act.planned_progress}
                      />
                    </td>
                    <td>
                      <span className={`badge ${act.status}`}>
                        {ACTIVITY_STATUS_LABEL[act.status]}
                      </span>
                    </td>
                    <td className="mono" style={{ color: "var(--mu)" }}>
                      {formatIsoDate(act.planned_end_date)}
                    </td>
                    <td>
                      {deletingId === act.id ? (
                        <div className="form-actions">
                          <button
                            type="button"
                            className="btn-danger btn-sm"
                            onClick={() => {
                              setDeletingId(null);
                              void onDelete(act);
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
                            onClick={() => onSelectAssignments(act)}
                          >
                            Alocações
                          </button>
                          {canWrite && !isHistory && (
                            <>
                              <button
                                type="button"
                                className="btn-secondary btn-sm"
                                onClick={() => onEdit(act)}
                              >
                                Editar
                              </button>
                              <button
                                type="button"
                                className="btn-danger btn-sm"
                                onClick={() => setDeletingId(act.id)}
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
