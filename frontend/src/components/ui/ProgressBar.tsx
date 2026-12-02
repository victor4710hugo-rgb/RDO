export function ProgressBar({
  actual,
  planned,
}: {
  actual: number;
  planned?: number | null;
}) {
  const safeActual = Math.max(0, Math.min(100, Math.round(actual)));
  const safePlanned =
    planned !== undefined && planned !== null && planned > 0
      ? Math.max(0, Math.min(100, Math.round(planned)))
      : null;

  return (
    <div
      className="pb"
      title={
        safePlanned !== null
          ? `Realizado: ${safeActual}% · Previsto: ${safePlanned}%`
          : `Realizado: ${safeActual}%`
      }
    >
      <div className="pb-track">
        <span className="pb-fill" style={{ width: `${safeActual}%` }} />
        {safePlanned !== null && (
          <span className="pb-plan" style={{ left: `${safePlanned}%` }} />
        )}
      </div>
      <span className="pb-val">{safeActual}%</span>
    </div>
  );
}
