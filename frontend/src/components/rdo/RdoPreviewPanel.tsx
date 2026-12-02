"use client";

import Link from "next/link";
import { FIELD_REPORT_STATUS_LABEL } from "@/lib/status-labels";
import type { FieldReport, FieldReportPayload } from "@/types";

function parseLegacy(raw?: string | null): FieldReportPayload | null {
  if (!raw) return null;
  try {
    return JSON.parse(raw) as FieldReportPayload;
  } catch {
    return null;
  }
}

export function RdoPreviewPanel({
  report,
  projectName,
  onEdit,
}: {
  report: FieldReport | null;
  projectName?: string;
  onEdit: (id: string) => void;
}) {
  if (!report) {
    return (
      <section className="card">
        <h3 className="card-head">Prévia do RDO</h3>
        <div className="state">Selecione um RDO na lista para inspecionar os detalhes.</div>
      </section>
    );
  }

  const legacy = parseLegacy(report.payload);
  const canEdit = report.status === "draft" || report.status === "rejected";

  return (
    <section className="card">
      <h3 className="card-head">
        <span className="mono">{report.report_number} · v{report.version}</span>
        <span className={`badge ${report.status}`}>{FIELD_REPORT_STATUS_LABEL[report.status]}</span>
      </h3>
      <div className="pad" style={{ display: "grid", gap: 14 }}>
        <dl className="dl">
          <dt>Projeto</dt><dd>{projectName ?? report.project_id}</dd>
          <dt>Data</dt><dd className="mono" style={{ color: "var(--tx)" }}>{report.report_date}</dd>
          <dt>Área / Frente</dt><dd>{report.area || "—"}</dd>
          <dt>Clima</dt><dd>{report.weather_condition || legacy?.weather || "—"}</dd>
          <dt>Jornada</dt><dd>{report.shift_start || "—"} – {report.shift_end || "—"}</dd>
          <dt>Observações</dt><dd>{report.general_notes || legacy?.notes || "Sem observações."}</dd>
        </dl>
        <div className="form-actions">
          <Link href={`/rdo/${report.id}`} className="btn-primary">Abrir / Aprovar</Link>
          {canEdit && (
            <button type="button" className="btn-secondary" onClick={() => onEdit(report.id)}>
              Editar RDO
            </button>
          )}
        </div>
      </div>
    </section>
  );
}
