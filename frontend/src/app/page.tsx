"use client";

import Link from "next/link";
import { useApi } from "@/lib/api";
import { averageProgress } from "@/lib/progress";
import {
  ACTIVITY_STATUS_LABEL,
  FIELD_REPORT_STATUS_LABEL,
  WORK_ORDER_STATUS_LABEL,
} from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import { rdoService } from "@/services/rdo";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";

export default function DashboardPage() {
  const projects = useApi(operationsService.projects);
  const workOrders = useApi(operationsService.workOrders);
  const activities = useApi(operationsService.activities);
  const reports = useApi(rdoService.list);

  const projectList = projects.data ?? [];
  const woList = workOrders.data ?? [];
  const actList = activities.data ?? [];
  const rdoList = reports.data ?? [];

  const openWos = woList.filter((w) => w.status !== "completed" && w.status !== "cancelled").length;
  const pendingApproval = rdoList.filter((r) => r.status === "submitted").length;
  const avgActual = averageProgress(actList);
  const avgPlanned = actList.length
    ? Math.round(actList.reduce((s, a) => s + a.planned_progress, 0) / actList.length)
    : 0;

  const woById = new Map(woList.map((w) => [w.id, w]));
  const projectById = new Map(projectList.map((p) => [p.id, p]));

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Dashboard Operacional</h1>
          <p>Visão consolidada de obras, ordens de serviço, avanço físico e aprovações de RDO.</p>
        </div>
        <div className="form-actions">
          <Link href="/rdo" className="btn-primary">+ Novo RDO</Link>
          <Link href="/ordens-servico" className="btn-secondary">Ordens de Serviço</Link>
        </div>
      </div>

      <div className="g k4">
        <div className="card kpi info">
          <small>Projetos ativos</small>
          <b>{projects.loading ? "—" : projectList.length}</b>
          <i>{projectList.filter((p) => p.status === "in_progress").length} em andamento</i>
        </div>
        <div className="card kpi">
          <small>OS abertas</small>
          <b>{workOrders.loading ? "—" : `${openWos}/${woList.length}`}</b>
          <i>{woList.filter((w) => w.status === "blocked").length} bloqueadas</i>
        </div>
        <div className="card kpi accent">
          <small>Avanço físico real</small>
          <b>{activities.loading ? "—" : `${avgActual}%`}</b>
          <i>previsto {avgPlanned}%</i>
        </div>
        <div className="card kpi ok">
          <small>RDOs para aprovar</small>
          <b>{reports.loading ? "—" : pendingApproval}</b>
          <i>{rdoList.length} emitidos no total</i>
        </div>
      </div>

      <div className="g c21">
        <section className="card">
          <h3 className="card-head">
            Execução por projeto <span>real × previsto</span>
          </h3>
          <div className="pad">
            <State loading={projects.loading} error={projects.error} empty={!projects.loading && projectList.length === 0} />
            {projectList.map((proj) => {
              const projWoIds = new Set(woList.filter((w) => w.project_id === proj.id).map((w) => w.id));
              const projActs = actList.filter((a) => projWoIds.has(a.work_order_id));
              const actual = averageProgress(projActs);
              const planned = projActs.length
                ? Math.round(projActs.reduce((s, a) => s + a.planned_progress, 0) / projActs.length)
                : 0;
              return (
                <div key={proj.id} style={{ marginBottom: 14 }}>
                  <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 4, gap: 8 }}>
                    <span style={{ fontWeight: 600 }}>{proj.name}</span>
                    <small style={{ color: "var(--mu)" }}>{proj.client_name}</small>
                  </div>
                  <ProgressBar actual={actual} planned={planned} />
                </div>
              );
            })}
          </div>
        </section>

        <section className="card">
          <h3 className="card-head">
            RDOs recentes <Link href="/rdo" style={{ color: "var(--act)", textDecoration: "none" }}>ver todos</Link>
          </h3>
          <div className="pad">
            <State loading={reports.loading} error={reports.error} empty={!reports.loading && rdoList.length === 0} />
            <div style={{ display: "grid", gap: 10 }}>
              {rdoList.slice(0, 5).map((rdo) => (
                <Link
                  key={rdo.id}
                  href={`/rdo/${rdo.id}`}
                  style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, textDecoration: "none", paddingBottom: 8, borderBottom: "1px solid var(--bd)" }}
                >
                  <div>
                    <div className="mono">{rdo.report_number}</div>
                    <small style={{ color: "var(--mu)" }}>
                      {projectById.get(rdo.project_id)?.name ?? rdo.project_id} · {rdo.report_date}
                    </small>
                  </div>
                  <span className={`badge ${rdo.status}`}>{FIELD_REPORT_STATUS_LABEL[rdo.status]}</span>
                </Link>
              ))}
            </div>
          </div>
        </section>
      </div>

      <div className="g c12">
        <section className="card">
          <h3 className="card-head">
            Atividades recentes <Link href="/atividades" style={{ color: "var(--act)", textDecoration: "none" }}>ver todas</Link>
          </h3>
          <State loading={activities.loading} error={activities.error} empty={!activities.loading && actList.length === 0} />
          {actList.length > 0 && (
            <div className="tw">
              <table>
                <thead>
                  <tr>
                    <th>Atividade</th>
                    <th>OS</th>
                    <th>Avanço (marca = previsto)</th>
                    <th>Status</th>
                  </tr>
                </thead>
                <tbody>
                  {actList.slice(0, 6).map((act) => (
                    <tr key={act.id}>
                      <td style={{ fontWeight: 500 }}>{act.title}</td>
                      <td className="id">{woById.get(act.work_order_id)?.number ?? "—"}</td>
                      <td><ProgressBar actual={act.actual_progress} planned={act.planned_progress} /></td>
                      <td><span className={`badge ${act.status}`}>{ACTIVITY_STATUS_LABEL[act.status]}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="card">
          <h3 className="card-head">
            Ordens de serviço <Link href="/ordens-servico" style={{ color: "var(--act)", textDecoration: "none" }}>ver todas</Link>
          </h3>
          <State loading={workOrders.loading} error={workOrders.error} empty={!workOrders.loading && woList.length === 0} />
          {woList.length > 0 && (
            <div className="tw">
              <table>
                <thead>
                  <tr><th>OS</th><th>Título</th><th>Status</th></tr>
                </thead>
                <tbody>
                  {woList.slice(0, 6).map((wo) => (
                    <tr key={wo.id}>
                      <td className="id">{wo.number}</td>
                      <td>{wo.title}</td>
                      <td><span className={`badge ${wo.status}`}>{WORK_ORDER_STATUS_LABEL[wo.status]}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
