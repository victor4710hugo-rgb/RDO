"use client";

import { State } from "@/components/State";
import { FIELD_REPORT_STATUS_LABEL } from "@/lib/status-labels";
import type { FieldReport } from "@/types";

export function RdoTable({
  reports,
  loading,
  error,
  activeId,
  outboxIds,
  projectNames,
  onSelect,
}: {
  reports: FieldReport[];
  loading: boolean;
  error: string | null;
  activeId?: string;
  outboxIds: Set<string>;
  projectNames: Map<string, string>;
  onSelect: (id: string) => void;
}) {
  return (
    <section className="card">
      <h3 className="card-head">
        RDOs emitidos <span>{reports.length} registros</span>
      </h3>
      <State loading={loading} error={error} empty={!loading && !error && reports.length === 0} />
      {reports.length > 0 && (
        <div className="tw">
          <table>
            <thead>
              <tr>
                <th>Nº</th>
                <th>Data</th>
                <th>Projeto</th>
                <th>Ver.</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {reports.map((rdo) => (
                <tr
                  key={rdo.id}
                  className={activeId === rdo.id ? "sel" : ""}
                  style={{ cursor: "pointer" }}
                  onClick={() => onSelect(rdo.id)}
                >
                  <td className="id">
                    {rdo.report_number}
                    {outboxIds.has(rdo.id) && (
                      <span className="badge rejected" style={{ marginLeft: 6, fontSize: 10 }}>
                        Offline
                      </span>
                    )}
                  </td>
                  <td className="mono" style={{ color: "var(--mu)" }}>{rdo.report_date}</td>
                  <td>{projectNames.get(rdo.project_id) ?? rdo.project_id}</td>
                  <td className="mono" style={{ color: "var(--mu)" }}>v{rdo.version}</td>
                  <td>
                    <span className={`badge ${rdo.status}`}>
                      {FIELD_REPORT_STATUS_LABEL[rdo.status]}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
