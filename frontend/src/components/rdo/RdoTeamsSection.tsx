"use client";

import type { FieldReportTeam, Team } from "@/types";

interface Props {
  teamsCatalog: Team[];
  entries: FieldReportTeam[];
  onChange: (entries: FieldReportTeam[]) => void;
}

export function RdoTeamsSection({ teamsCatalog, entries, onChange }: Props) {
  function addTeam() {
    const first = teamsCatalog[0];
    if (!first) return;
    onChange([
      ...entries,
      { team_id: first.id, workforce_mode: "aggregate", workers_count: 1, hours_worked: 8 },
    ]);
  }

  function updateEntry(index: number, patch: Partial<FieldReportTeam>) {
    onChange(entries.map((item, i) => (i === index ? { ...item, ...patch } : item)));
  }

  function removeEntry(index: number) {
    onChange(entries.filter((_, i) => i !== index));
  }

  return (
    <fieldset style={{ border: "1px solid var(--bd)", borderRadius: 8, padding: 12, margin: "12px 0" }}>
      <legend style={{ fontWeight: 600, padding: "0 6px" }}>Equipes e Efetivo</legend>
      <div style={{ display: "grid", gap: 8 }}>
        {entries.map((entry, idx) => (
          <div key={`${entry.team_id}-${idx}`} style={{ display: "grid", gap: 8, gridTemplateColumns: "1fr 90px 90px auto", alignItems: "center" }}>
            <select
              value={entry.team_id}
              onChange={(e) => updateEntry(idx, { team_id: e.target.value })}
              style={{ padding: 6 }}
            >
              {teamsCatalog.map((t) => (
                <option key={t.id} value={t.id}>{t.name}</option>
              ))}
            </select>
            <input
              type="number"
              min={0}
              value={entry.workers_count ?? 0}
              placeholder="Efetivo"
              title="Quantidade de trabalhadores"
              onChange={(e) => updateEntry(idx, { workers_count: Math.max(0, Number(e.target.value) || 0) })}
              style={{ padding: 6 }}
            />
            <input
              type="number"
              min={0}
              step="0.5"
              value={entry.hours_worked ?? 8}
              placeholder="Horas"
              title="Horas trabalhadas"
              onChange={(e) => updateEntry(idx, { hours_worked: Math.max(0, Number(e.target.value) || 0) })}
              style={{ padding: 6 }}
            />
            <button type="button" className="chip" onClick={() => removeEntry(idx)}>
              Remover
            </button>
          </div>
        ))}
        <div>
          <button type="button" className="chip" disabled={teamsCatalog.length === 0} onClick={addTeam}>
            + Adicionar equipe
          </button>
        </div>
      </div>
    </fieldset>
  );
}
