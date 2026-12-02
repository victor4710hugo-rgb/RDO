"use client";

import type { FieldReportOccurrence, OccurrenceSeverity } from "@/types";

interface Props {
  occurrences: FieldReportOccurrence[];
  onChange: (next: FieldReportOccurrence[]) => void;
}

export function RdoOccurrencesSection({ occurrences, onChange }: Props) {
  function addOccurrence() {
    onChange([
      ...occurrences,
      { title: "", description: "", occurrence_type: "operacional", severity: "medium" },
    ]);
  }

  function update(index: number, patch: Partial<FieldReportOccurrence>) {
    onChange(occurrences.map((item, i) => (i === index ? { ...item, ...patch } : item)));
  }

  function remove(index: number) {
    onChange(occurrences.filter((_, i) => i !== index));
  }

  return (
    <fieldset style={{ border: "1px solid var(--bd)", borderRadius: 8, padding: 12, margin: "12px 0" }}>
      <legend style={{ fontWeight: 600, padding: "0 6px" }}>Ocorrências</legend>
      <div style={{ display: "grid", gap: 10 }}>
        {occurrences.map((occ, idx) => (
          <div key={idx} style={{ display: "grid", gap: 6, borderBottom: "1px solid var(--bd)", paddingBottom: 8 }}>
            <div style={{ display: "grid", gap: 6, gridTemplateColumns: "1fr 120px 110px auto" }}>
              <input
                placeholder="Título da ocorrência"
                value={occ.title}
                onChange={(e) => update(idx, { title: e.target.value })}
                style={{ padding: 6 }}
              />
              <input
                placeholder="Tipo (ex: clima)"
                value={occ.occurrence_type}
                onChange={(e) => update(idx, { occurrence_type: e.target.value })}
                style={{ padding: 6 }}
              />
              <select
                value={occ.severity}
                onChange={(e) => update(idx, { severity: e.target.value as OccurrenceSeverity })}
                style={{ padding: 6 }}
              >
                <option value="low">Baixa</option>
                <option value="medium">Média</option>
                <option value="high">Alta</option>
                <option value="critical">Crítica</option>
              </select>
              <button type="button" className="chip" onClick={() => remove(idx)}>
                Remover
              </button>
            </div>
            <textarea
              rows={2}
              placeholder="Descrição detalhada da ocorrência..."
              value={occ.description}
              onChange={(e) => update(idx, { description: e.target.value })}
              style={{ padding: 6, width: "100%" }}
            />
          </div>
        ))}
        <div>
          <button type="button" className="chip" onClick={addOccurrence}>
            + Registrar ocorrência
          </button>
        </div>
      </div>
    </fieldset>
  );
}
