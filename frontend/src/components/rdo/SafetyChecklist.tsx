"use client";

import type {
  ChecklistAnswerValue,
  ChecklistTemplate,
  FieldReportChecklistAnswer,
} from "@/types";

const ANSWER_OPTIONS: { value: ChecklistAnswerValue; label: string }[] = [
  { value: "compliant", label: "Conforme" },
  { value: "non_compliant", label: "Não conforme" },
  { value: "not_applicable", label: "N/A" },
  { value: "not_checked", label: "Pendente" },
];

export function SafetyChecklist({
  template,
  answers,
  onChange,
}: {
  template: ChecklistTemplate | null;
  answers: FieldReportChecklistAnswer[];
  onChange: (itemId: string, answer: ChecklistAnswerValue) => void;
}) {
  if (!template) return null;

  const answerMap = new Map(answers.map((a) => [a.checklist_item_id, a.answer]));

  return (
    <fieldset style={{ border: "1px solid var(--bd)", borderRadius: 8, padding: 12, margin: "12px 0" }}>
      <legend style={{ fontWeight: 600, padding: "0 6px" }}>
        {template.name} ({template.items.length} itens)
      </legend>
      <div style={{ display: "grid", gap: 8 }}>
        {template.items.map((item) => {
          const current = answerMap.get(item.id) ?? "not_checked";
          return (
            <div
              key={item.id}
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                gap: 8,
                flexWrap: "wrap",
              }}
            >
              <span style={{ flex: 1, minWidth: 220 }}>
                {item.sequence}. {item.description}
                {item.is_critical ? " *" : ""}
              </span>
              <select
                value={current}
                onChange={(e) => onChange(item.id, e.target.value as ChecklistAnswerValue)}
                style={{ padding: "4px 8px" }}
              >
                {ANSWER_OPTIONS.map((opt) => (
                  <option key={opt.value} value={opt.value}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </div>
          );
        })}
      </div>
    </fieldset>
  );
}
