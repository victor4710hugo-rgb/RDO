"use client";

import type { FieldReport, SyncConflict } from "@/types";

function parseReport(raw: string): Partial<FieldReport> {
  try {
    return JSON.parse(raw) as Partial<FieldReport>;
  } catch {
    return {};
  }
}

export function ConflictCard({
  conflict,
  busy,
  onResolve,
}: {
  conflict: SyncConflict;
  busy: boolean;
  onResolve: (id: string, resolution: "keep_server" | "apply_client") => void;
}) {
  const client = parseReport(conflict.client_payload);
  const server = parseReport(conflict.server_payload);

  return (
    <article className="card" style={{ marginBottom: 12 }}>
      <h3 className="card-head">
        <span>
          Conflito · <span className="mono">{server.report_number ?? client.report_number ?? conflict.entity_id}</span>
        </span>
        <span className="badge blocked">
          Dispositivo v{conflict.client_version} × Servidor v{conflict.server_version}
        </span>
      </h3>
      <div className="pad" style={{ display: "grid", gap: 12 }}>
        <div className="grid two" style={{ marginBottom: 0 }}>
          <div className="fieldset-box">
            <strong style={{ display: "block", marginBottom: 6 }}>Versão do Dispositivo (v{conflict.client_version})</strong>
            <dl className="dl">
              <dt>Data</dt><dd>{client.report_date ?? "—"}</dd>
              <dt>Status</dt><dd>{client.status ?? "—"}</dd>
              <dt>Clima</dt><dd>{client.weather_condition ?? "—"}</dd>
              <dt>Notas</dt><dd>{client.general_notes || "—"}</dd>
            </dl>
          </div>
          <div className="fieldset-box">
            <strong style={{ display: "block", marginBottom: 6 }}>Versão do Servidor (v{conflict.server_version})</strong>
            <dl className="dl">
              <dt>Data</dt><dd>{server.report_date ?? "—"}</dd>
              <dt>Status</dt><dd>{server.status ?? "—"}</dd>
              <dt>Clima</dt><dd>{server.weather_condition ?? "—"}</dd>
              <dt>Notas</dt><dd>{server.general_notes || "—"}</dd>
            </dl>
          </div>
        </div>
        <div className="form-actions">
          <button
            type="button"
            className="btn-secondary"
            disabled={busy}
            onClick={() => onResolve(conflict.id, "keep_server")}
          >
            Manter versão do servidor
          </button>
          <button
            type="button"
            className="btn-primary"
            disabled={busy}
            onClick={() => onResolve(conflict.id, "apply_client")}
          >
            Aplicar versão do dispositivo
          </button>
        </div>
      </div>
    </article>
  );
}
