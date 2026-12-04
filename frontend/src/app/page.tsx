"use client";

import Link from "next/link";
import { useAuth } from "@/components/auth/AuthProvider";
import { DashboardDetails } from "@/components/dashboard/DashboardDetails";
import { HealthRatiosPanel } from "@/components/dashboard/HealthRatiosPanel";
import { hasPermission, isManagement, scopeLabel } from "@/lib/access";
import { useApi } from "@/lib/api";
import { averageProgress } from "@/lib/progress";
import { dashboardService } from "@/services/dashboard";
import { operationsService } from "@/services/operations";
import { rdoService } from "@/services/rdo";

export default function DashboardPage() {
  const { user } = useAuth();
  const manager = isManagement(user);
  const scope = user?.visibility_scope;
  const unlinked = Boolean(user) && !manager && scope === "none";
  const fieldOnly = Boolean(user) && !manager && scope === "activity";
  const canProjects = Boolean(user) && hasPermission(user, "projects.read") && !fieldOnly;
  const canOrders = Boolean(user) && hasPermission(user, "work_orders.read") && !fieldOnly;
  const canActivities = Boolean(user) && hasPermission(user, "activities.read");
  const canRdo = Boolean(user) && hasPermission(user, "rdo.read");
  const canWriteRdo = Boolean(user) && hasPermission(user, "rdo.write") && !unlinked;

  const health = useApi(dashboardService.healthRatios, Boolean(user));
  const projects = useApi(operationsService.projects, canProjects);
  const orders = useApi(operationsService.workOrders, canOrders);
  const activities = useApi(operationsService.activities, canActivities);
  const reports = useApi(rdoService.list, canRdo);

  const projectList = projects.data ?? [];
  const orderList = orders.data ?? [];
  const activityList = activities.data ?? [];
  const reportList = reports.data ?? [];
  const openOrders = orderList.filter(
    (item) => item.status !== "completed" && item.status !== "cancelled",
  ).length;
  const pending = reportList.filter((item) => item.status === "submitted").length;
  const actual = averageProgress(activityList);
  const planned = activityList.length
    ? Math.round(
        activityList.reduce((sum, item) => sum + item.planned_progress, 0) /
          activityList.length,
      )
    : 0;
  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Dashboard Operacional</h1>
          <p>
            {manager
              ? "Visão consolidada de obras, ordens de serviço e aprovações de RDO."
              : `Painel filtrado para o seu escopo${scopeLabel(scope) ? ` (${scopeLabel(scope)})` : ""}${user?.order_number ? ` · Matrícula ${user.order_number}` : ""}.`}
          </p>
        </div>
        <div className="form-actions">
          {canWriteRdo && <Link href="/rdo" className="btn-primary">+ Novo RDO</Link>}
          {canOrders && <Link href="/ordens-servico" className="btn-secondary">Ordens de Serviço</Link>}
          {!canOrders && canActivities && <Link href="/atividades" className="btn-secondary">Minhas Atividades</Link>}
        </div>
      </div>

      {unlinked && (
        <section className="card" style={{ marginBottom: 16 }}>
          <h3 className="card-head">Conta aguardando vínculo operacional <span>ação da gerência</span></h3>
          <div className="pad">
            Solicite ao gerente ou administrador a vinculação do seu cadastro
            operacional ao número <span className="mono">PES-XXXX</span>.
          </div>
        </section>
      )}

      <HealthRatiosPanel
        data={health.data}
        loading={health.loading}
        error={health.error}
        isManager={manager}
      />

      <div className="g k4">
        {canProjects && (
          <div className="card kpi info">
            <small>{manager ? "Projetos ativos" : "Meus projetos"}</small>
            <b>{projects.loading ? "—" : projectList.length}</b>
            <i>{projectList.filter((item) => item.status === "in_progress").length} em andamento</i>
          </div>
        )}
        {canOrders && (
          <div className="card kpi">
            <small>{manager ? "OS abertas" : "Minhas OS abertas"}</small>
            <b>{orders.loading ? "—" : `${openOrders}/${orderList.length}`}</b>
            <i>{orderList.filter((item) => item.status === "blocked").length} bloqueadas</i>
          </div>
        )}
        {canActivities && (
          <div className="card kpi accent">
            <small>Avanço físico real</small>
            <b>{activities.loading ? "—" : `${actual}%`}</b>
            <i>previsto {planned}%</i>
          </div>
        )}
        {canRdo && (
          <div className="card kpi ok">
            <small>RDOs para aprovar</small>
            <b>{reports.loading ? "—" : pending}</b>
            <i>{reportList.length} emitidos no total</i>
          </div>
        )}
      </div>
      <DashboardDetails
        manager={manager}
        canProjects={canProjects}
        canOrders={canOrders}
        canActivities={canActivities}
        canRdo={canRdo}
        projects={projects}
        orders={orders}
        activities={activities}
        reports={reports}
      />
    </div>
  );
}
