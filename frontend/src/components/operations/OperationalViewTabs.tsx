import type { OperationalView } from "@/types/assignment";

interface OperationalViewTabsProps {
  view: OperationalView;
  activeLabel: string;
  historyLabel: string;
  onChange: (view: OperationalView) => void;
}

export function OperationalViewTabs({
  view,
  activeLabel,
  historyLabel,
  onChange,
}: OperationalViewTabsProps) {
  return (
    <div className="form-actions" style={{ marginBottom: 12 }}>
      <button type="button" className={view === "active" ? "btn-primary btn-sm" : "btn-secondary btn-sm"} onClick={() => onChange("active")}>
        {activeLabel}
      </button>
      <button type="button" className={view === "history" ? "btn-primary btn-sm" : "btn-secondary btn-sm"} onClick={() => onChange("history")}>
        {historyLabel}
      </button>
    </div>
  );
}
