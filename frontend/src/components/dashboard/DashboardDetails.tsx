"use client";

import Link from "next/link";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { formatIsoDate } from "@/lib/access";
import { averageProgress } from "@/lib/progress";
import {
  ACTIVITY_STATUS_LABEL,
  FIELD_REPORT_STATUS_LABEL,
  WORK_ORDER_STATUS_LABEL,
} from "@/lib/status-labels";
import type { Activity, FieldReport, Project, WorkOrder } from "@/types";

interface QueryResult<T> {
  data: T[] | null;
  loading: boolean;
  error: string | null;
}

interface DashboardDetailsProps {
  manager: boolean;
  canProjects: boolean;
  canOrders: boolean;
  canActivities: boolean;
  canRdo: boolean;
  projects: QueryResult<Project>;
  orders: QueryResult<WorkOrder>;
  activities: QueryResult<Activity>;
  reports: QueryResult<FieldReport>;
}

export function DashboardDetails({
  manager,
  canProjects,
  canOrders,
  canActivities,
  canRdo,
  projects,
  orders,
  activities,
  reports,
}: DashboardDetailsProps) {
  const projectList = projects.data ?? [];
  const orderList = orders.data ?? [];
  const activityList = activities.data ?? [];
  const reportList = reports.data ?? [];
  const orderById = new Map(orderList.map((item) => [item.id, item]));
  const projectById = new Map(projectList.map((item) => [item.id, item]));

  return (
    <>
      {(canProjects || canRdo) && (
        <div className="g c21">
          {canProjects && (
            <section className="card">
              <h3 className="card-head">Execução por projeto <span>real × previsto</span></h3>
              <div className="pad">
                <State loading={projects.loading} error={projects.error} empty={!projects.loading && projectList.length === 0} />
                {projectList.map((project) => {
                  const ids = new Set(orderList.filter((order) => order.project_id === project.id).map((order) => order.id));
                  const related = activityList.filter((activity) => ids.has(activity.work_order_id));
                  return (
                    <div key={project.id} style={{ marginBottom: 14 }}>
                      <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 4, gap: 8 }}>
                        <span style={{ fontWeight: 600 }}>{project.name}</span>
                        <small style={{ color: "var(--mu)" }}>{project.client_name}</small>
                      </div>
                      <ProgressBar
                        actual={averageProgress(related)}
                        planned={related.length ? Math.round(related.reduce((sum, item) => sum + item.planned_progress, 0) / related.length) : 0}
                      />
                    </div>
                  );
                })}
              </div>
            </section>
          )}
          {canRdo && (
            <section className="card">
              <h3 className="card-head">
                RDOs recentes <Link href="/rdo" style={{ color: "var(--act)", textDecoration: "none" }}>ver todos</Link>
              </h3>
              <div className="pad">
                <State loading={reports.loading} error={reports.error} empty={!reports.loading && reportList.length === 0} />
                <div style={{ display: "grid", gap: 10 }}>
                  {reportList.slice(0, 5).map((report) => (
                    <Link key={report.id} href={`/rdo/${report.id}`} style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 10, textDecoration: "none", paddingBottom: 8, borderBottom: "1px solid var(--bd)" }}>
                      <div>
                        <div className="mono">{report.report_number}</div>
                        <small style={{ color: "var(--mu)" }}>{projectById.get(report.project_id)?.name ?? report.project_id} · {formatIsoDate(report.report_date)}</small>
                      </div>
                      <span className={`badge ${report.status}`}>{FIELD_REPORT_STATUS_LABEL[report.status]}</span>
                    </Link>
                  ))}
                </div>
              </div>
            </section>
          )}
        </div>
      )}

      {(canActivities || canOrders) && (
        <div className="g c12">
          {canActivities && (
            <section className="card">
              <h3 className="card-head">{manager ? "Atividades recentes" : "Minhas atividades"} <Link href="/atividades" style={{ color: "var(--act)", textDecoration: "none" }}>ver todas</Link></h3>
              <State loading={activities.loading} error={activities.error} empty={!activities.loading && activityList.length === 0} />
              {activityList.length > 0 && (
                <div className="tw">
                  <table>
                    <thead><tr><th>Atividade</th>{canOrders && <th>OS</th>}<th>Avanço</th><th>Status</th></tr></thead>
                    <tbody>{activityList.slice(0, 6).map((activity) => (
                      <tr key={activity.id}>
                        <td style={{ fontWeight: 500 }}>{activity.title}</td>
                        {canOrders && <td className="id">{orderById.get(activity.work_order_id)?.number ?? "—"}</td>}
                        <td><ProgressBar actual={activity.actual_progress} planned={activity.planned_progress} /></td>
                        <td><span className={`badge ${activity.status}`}>{ACTIVITY_STATUS_LABEL[activity.status]}</span></td>
                      </tr>
                    ))}</tbody>
                  </table>
                </div>
              )}
            </section>
          )}
          {canOrders && (
            <section className="card">
              <h3 className="card-head">{manager ? "Ordens de serviço" : "Minhas ordens de serviço"} <Link href="/ordens-servico" style={{ color: "var(--act)", textDecoration: "none" }}>ver todas</Link></h3>
              <State loading={orders.loading} error={orders.error} empty={!orders.loading && orderList.length === 0} />
              {orderList.length > 0 && (
                <div className="tw">
                  <table>
                    <thead><tr><th>OS</th><th>Título</th><th>Status</th></tr></thead>
                    <tbody>{orderList.slice(0, 6).map((order) => (
                      <tr key={order.id}>
                        <td className="id">{order.number}</td>
                        <td>{order.title}</td>
                        <td><span className={`badge ${order.status}`}>{WORK_ORDER_STATUS_LABEL[order.status]}</span></td>
                      </tr>
                    ))}</tbody>
                  </table>
                </div>
              )}
            </section>
          )}
        </div>
      )}
    </>
  );
}
