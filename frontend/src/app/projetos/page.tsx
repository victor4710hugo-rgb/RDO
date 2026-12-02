"use client";

import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import ProjectForm from "@/components/operations/ProjectForm";
import { State } from "@/components/State";
import { ProgressBar } from "@/components/ui/ProgressBar";
import { ApiError, useApi } from "@/lib/api";
import { averageProgress } from "@/lib/progress";
import { PROJECT_STATUS_LABEL, WORKFORCE_MODE_LABEL } from "@/lib/status-labels";
import { operationsService } from "@/services/operations";
import type { Project, ProjectInput, ProjectStatus } from "@/types";

export default function ProjectsPage() {
  const { user } = useAuth();
  const canWrite = user?.role === "admin" || Boolean(user?.permissions?.includes("projects.write"));

  const projects = useApi(operationsService.projects);
  const clients = useApi(operationsService.clients);
  const workOrders = useApi(operationsService.workOrders);
  const activities = useApi(operationsService.activities);

  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState<ProjectStatus | "">("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Project | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  const allProjects = projects.data ?? [];
  const woList = workOrders.data ?? [];
  const actList = activities.data ?? [];

  const filtered = allProjects.filter((p) => {
    const matchText = `${p.name} ${p.client_name ?? ""}`.toLowerCase().includes(search.toLowerCase());
    const matchStatus = !statusFilter || p.status === statusFilter;
    return matchText && matchStatus;
  });

  function openForm(target: Project | null) {
    setEditing(target);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  async function handleSave(input: ProjectInput, newClientName?: string) {
    setSubmitting(true);
    setActionError(null);
    try {
      let clientId = input.client_id;
      if (newClientName) {
        const createdClient = await operationsService.createClient(newClientName);
        clientId = createdClient.id;
        clients.reload();
      }
      const payload: ProjectInput = { ...input, client_id: clientId };
      if (editing) {
        await operationsService.updateProject(editing.id, payload);
        setFeedback(`Projeto "${payload.name}" atualizado.`);
      } else {
        await operationsService.createProject(payload);
        setFeedback(`Projeto "${payload.name}" criado.`);
      }
      setFormOpen(false);
      setEditing(null);
      projects.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao salvar projeto.");
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(target: Project) {
    if (!window.confirm(`Deseja excluir o projeto "${target.name}"?`)) return;
    setActionError(null);
    setFeedback(null);
    try {
      await operationsService.deleteProject(target.id);
      setFeedback(`Projeto "${target.name}" excluído.`);
      projects.reload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao excluir projeto.");
    }
  }

  return (
    <div className="fade-in">
      <div className="ph">
        <div>
          <h1>Projetos e Obras</h1>
          <p>Carteira de projetos por cliente, controle de efetivo e avanço físico.</p>
        </div>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Novo projeto
          </button>
        )}
      </div>

      <div className="g k4">
        <div className="card kpi info"><small>Projetos</small><b>{allProjects.length}</b><i>carteira total</i></div>
        <div className="card kpi accent"><small>Em andamento</small><b>{allProjects.filter((p) => p.status === "in_progress").length}</b><i>em execução</i></div>
        <div className="card kpi"><small>Planejados</small><b>{allProjects.filter((p) => p.status === "planned").length}</b><i>a iniciar</i></div>
        <div className="card kpi ok"><small>Concluídos</small><b>{allProjects.filter((p) => p.status === "completed").length}</b><i>entregues</i></div>
      </div>

      <div className="fl">
        <label className="search">
          <input placeholder="Pesquisar projeto ou cliente…" value={search} onChange={(e) => setSearch(e.target.value)} />
        </label>
        <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value as ProjectStatus | "")}>
          <option value="">Todos os status</option>
          {(Object.entries(PROJECT_STATUS_LABEL) as [ProjectStatus, string][]).map(([k, v]) => (
            <option key={k} value={k}>{v}</option>
          ))}
        </select>
      </div>

      {feedback && <p role="status" className="alert alert-ok">{feedback}</p>}
      {!formOpen && actionError && <p role="alert" className="alert alert-err">{actionError}</p>}

      {formOpen && (
        <ProjectForm
          key={editing?.id ?? "new"}
          clients={clients.data ?? []}
          editing={editing}
          submitting={submitting}
          error={actionError}
          onSave={handleSave}
          onCancel={() => { setFormOpen(false); setEditing(null); }}
        />
      )}

      <section className="card">
        <h3 className="card-head">Carteira de projetos <span>{filtered.length} registros</span></h3>
        <State loading={projects.loading} error={projects.error} empty={!projects.loading && !projects.error && filtered.length === 0} />
        {filtered.length > 0 && (
          <div className="tw">
            <table>
              <thead>
                <tr>
                  <th>Projeto</th>
                  <th>Cliente</th>
                  <th>Efetivo</th>
                  <th>Avanço (marca = previsto)</th>
                  <th>Término</th>
                  <th>Status</th>
                  {canWrite && <th>Ações</th>}
                </tr>
              </thead>
              <tbody>
                {filtered.map((p) => {
                  const pWoIds = new Set(woList.filter((w) => w.project_id === p.id).map((w) => w.id));
                  const pActs = actList.filter((a) => pWoIds.has(a.work_order_id));
                  const actual = averageProgress(pActs);
                  const planned = pActs.length ? Math.round(pActs.reduce((s, a) => s + a.planned_progress, 0) / pActs.length) : null;
                  return (
                    <tr key={p.id}>
                      <td style={{ fontWeight: 600 }}>{p.name}</td>
                      <td>{p.client_name}</td>
                      <td>{WORKFORCE_MODE_LABEL[p.workforce_control_mode] ?? p.workforce_control_mode}</td>
                      <td><ProgressBar actual={actual} planned={planned} /></td>
                      <td className="mono" style={{ color: "var(--mu)" }}>{p.end_date || "—"}</td>
                      <td><span className={`badge ${p.status}`}>{PROJECT_STATUS_LABEL[p.status]}</span></td>
                      {canWrite && (
                        <td>
                          <div className="form-actions">
                            <button type="button" className="btn-secondary btn-sm" onClick={() => openForm(p)}>Editar</button>
                            <button type="button" className="btn-danger btn-sm" onClick={() => void handleDelete(p)}>Excluir</button>
                          </div>
                        </td>
                      )}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
