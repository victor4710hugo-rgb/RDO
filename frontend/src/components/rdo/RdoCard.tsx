"use client";

import Link from "next/link";
import type { FieldReport, FieldReportPayload, FieldReportStatus } from "@/types";

export const RDO_STATUS_LABEL: Record<FieldReportStatus, string> = {
  draft: "Rascunho",
  submitted: "Enviado",
  approved: "Aprovado",
  rejected: "Rejeitado",
  closed: "Fechado",
};

function parsePayload(raw?: string | null): FieldReportPayload | null {
  if (!raw) return null;
  try {
    return JSON.parse(raw) as FieldReportPayload;
  } catch {
    return null;
  }
}

export function RdoCard({
  report,
  projectName,
  onEdit,
}: {
  report: FieldReport;
  projectName?: string;
  onEdit?: (reportId: string) => void;
}) {
  const legacy = parsePayload(report.payload);
  const weather = report.weather_condition || legacy?.weather;
  const notes = report.general_notes || legacy?.notes;
  const canEdit = report.status === "draft" || report.status === "rejected";

  return (
    <div className="glass row" style={{ alignItems: "flex-start" }}>
      <div className="ico-box">RDO</div>
      <div className="grow">
        <h3>
          {report.report_number}
          {projectName ? ` · ${projectName}` : ""}
        </h3>
        <p>
          Data: {report.report_date} · v{report.version}
          {report.area ? ` · ${report.area}` : ""}
          {weather ? ` · ${weather}` : ""}
        </p>
        {notes && <p style={{ marginTop: 4, opacity: 0.85 }}>{notes}</p>}
        <div className="inline-actions">
          <Link href={`/rdo/${report.id}`} className="btn-primary">
            Ver / Aprovar
          </Link>
          {canEdit && onEdit && (
            <button type="button" className="btn-secondary" onClick={() => onEdit(report.id)}>
              Editar
            </button>
          )}
        </div>
      </div>
      <span className={`badge ${report.status}`}>
        {RDO_STATUS_LABEL[report.status] ?? report.status}
      </span>
    </div>
  );
}
