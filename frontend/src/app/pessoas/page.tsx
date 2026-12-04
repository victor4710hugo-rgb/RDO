"use client";

import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import { OrganizationsTab } from "@/components/workforce/OrganizationsTab";
import { TeamsTab } from "@/components/workforce/TeamsTab";
import { WorkersTab } from "@/components/workforce/WorkersTab";
import { hasPermission, isManagement } from "@/lib/access";
import { ApiError, useApi } from "@/lib/api";
import { operationsService } from "@/services/operations";
import { usersService } from "@/services/users";
import { workforceService } from "@/services/workforce";
import type { Worker, WorkerInput } from "@/types/workforce";

type Tab = "workers" | "organizations" | "teams";

export default function PessoasPage() {
  const { user } = useAuth();
  const canRead = hasPermission(user, "projects.read");
  const canWrite = hasPermission(user, "projects.write");
  const canReadTeams = hasPermission(user, "rdo.read");
  const canLinkUser = isManagement(user);
  const canListUsers = hasPermission(user, "users.manage");
  const [tab, setTab] = useState<Tab>("workers");
  const [feedback, setFeedback] = useState<string | null>(null);

  const workers = useApi(workforceService.listWorkers, canRead);
  const organizations = useApi(workforceService.listOrganizations, canRead);
  const clients = useApi(operationsService.clients, canRead);
  const teams = useApi(workforceService.listTeams, canRead && canReadTeams);
  const users = useApi(usersService.list, canLinkUser && canListUsers);

  if (!canRead) {
    return <section className="card pad"><h1>Acesso restrito (403)</h1><p>Seu perfil não possui permissão para consultar pessoas e equipes.</p></section>;
  }

  async function saveWorker(input: WorkerInput, editingId?: string) {
    try {
      if (editingId) {
        const updated = await workforceService.updateWorker(editingId, input);
        setFeedback(`Pessoa ${updated.name} (${updated.order_number}) atualizada.`);
      } else {
        const created = await workforceService.createWorker(input);
        setFeedback(`Pessoa cadastrada com matrícula ${created.order_number}.`);
      }
      workers.reload();
    } catch (err) {
      throw new Error(err instanceof ApiError ? err.message : "Erro ao salvar pessoa.");
    }
  }

  async function linkWorker(workerId: string, userId: string) {
    try {
      await workforceService.linkWorkerUser(workerId, userId);
      setFeedback("Vínculo 1:1 com conta de acesso confirmado.");
      workers.reload();
    } catch (err) {
      throw new Error(err instanceof ApiError ? err.message : "Erro ao vincular conta.");
    }
  }

  async function deleteWorker(worker: Worker) {
    if (!window.confirm(`Inativar ${worker.name} (${worker.order_number})?`)) return;
    try {
      await workforceService.deleteWorker(worker.id);
      setFeedback(`${worker.name} (${worker.order_number}) inativado.`);
      workers.reload();
    } catch (err) {
      setFeedback(err instanceof ApiError ? err.message : "Erro ao excluir pessoa.");
    }
  }

  const workerList = workers.data ?? [];
  return (
    <div className="fade-in">
      <div className="ph">
        <div><h1>Pessoas, Empresas e Equipes</h1><p>Cadastro operacional separado do login, com matrícula <span className="mono">PES-XXXX</span>.</p></div>
      </div>
      {feedback && <div role="status" className="alert alert-ok" style={{ marginBottom: 14 }}>{feedback}</div>}
      <div className="form-actions" style={{ marginBottom: 14 }}>
        <button type="button" className={tab === "workers" ? "btn-primary btn-sm" : "btn-secondary btn-sm"} onClick={() => setTab("workers")}>Pessoas ({workerList.length})</button>
        <button type="button" className={tab === "organizations" ? "btn-primary btn-sm" : "btn-secondary btn-sm"} onClick={() => setTab("organizations")}>Empresas ({(organizations.data ?? []).length})</button>
        {canReadTeams && <button type="button" className={tab === "teams" ? "btn-primary btn-sm" : "btn-secondary btn-sm"} onClick={() => setTab("teams")}>Equipes ({(teams.data ?? []).length})</button>}
      </div>
      {tab === "workers" && (
        <WorkersTab
          workers={workerList}
          organizations={organizations.data ?? []}
          clients={clients.data ?? []}
          users={users.data}
          loading={workers.loading}
          error={workers.error}
          canWrite={canWrite}
          canLinkUser={canLinkUser}
          canListUsers={canListUsers}
          onSave={saveWorker}
          onLink={linkWorker}
          onDelete={deleteWorker}
          onReload={workers.reload}
        />
      )}
      {tab === "organizations" && (
        <OrganizationsTab organizations={organizations.data ?? []} loading={organizations.loading} error={organizations.error} canWrite={canWrite} onReload={organizations.reload} />
      )}
      {tab === "teams" && canReadTeams && (
        <TeamsTab teams={teams.data ?? []} organizations={organizations.data ?? []} workers={workerList} loading={teams.loading} error={teams.error} canWrite={canWrite} onReload={teams.reload} />
      )}
    </div>
  );
}
