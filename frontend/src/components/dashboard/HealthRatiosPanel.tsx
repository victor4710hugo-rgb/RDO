"use client";

import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import type { EntityHealthRatio, HealthRatiosResponse } from "@/types/dashboard";

interface HealthRatiosPanelProps {
  data: HealthRatiosResponse | null;
  loading: boolean;
  error: string | null;
  isManager: boolean;
}

function RatioRow({
  label,
  ratio,
}: {
  label: string;
  ratio: EntityHealthRatio;
}) {
  const blocked = ratio.blocked_pct ?? 0;

  return (
    <div style={{ marginBottom: 14 }}>
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "baseline",
          gap: 8,
          marginBottom: 4,
        }}
      >
        <span style={{ fontWeight: 600 }}>{label}</span>
        <small style={{ color: "var(--mu)" }}>
          {ratio.on_schedule_pct.toFixed(1)}% no prazo ·{" "}
          {ratio.delayed_pct.toFixed(1)}% atrasados
          {blocked > 0 ? ` · ${blocked.toFixed(1)}% bloqueados` : ""}
        </small>
      </div>
      <ProgressBar actual={Math.round(ratio.on_schedule_pct)} planned={100} />
    </div>
  );
}

export function HealthRatiosPanel({
  data,
  loading,
  error,
  isManager,
}: HealthRatiosPanelProps) {
  return (
    <section className="card" style={{ marginBottom: 16 }}>
      <h3 className="card-head">
        Saúde Operacional Geral <span>indicadores percentuais relativos</span>
      </h3>
      <div className="pad">
        <State
          loading={loading}
          error={error}
          empty={!loading && !error && !data}
        />
        {data && (
          <div className="g c21" style={{ marginBottom: 0 }}>
            <div>
              <RatioRow label="Projetos" ratio={data.projects} />
              <RatioRow label="Ordens de Serviço" ratio={data.work_orders} />
              <RatioRow label="Atividades" ratio={data.activities} />
            </div>
            <div style={{ display: "grid", gap: 10, alignContent: "start" }}>
              <div className="card kpi info" style={{ margin: 0 }}>
                <small>
                  {isManager ? "Atividades ativas (360°)" : "Minhas atividades ativas"}
                </small>
                <b>{data.my_scope.active_count}</b>
                <i>{data.my_scope.delayed_count} em atraso ou abaixo do previsto</i>
              </div>
              <div className="card kpi ok" style={{ margin: 0 }}>
                <small>
                  {isManager ? "Concluídas (global)" : "Meu histórico concluído"}
                </small>
                <b>{data.my_scope.completed_history_count}</b>
                <i>registros imutáveis preservados</i>
              </div>
            </div>
          </div>
        )}
      </div>
    </section>
  );
}
