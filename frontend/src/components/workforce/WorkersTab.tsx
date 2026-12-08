"use client";

import { useState } from "react";
import { State } from "@/components/State";
import type { Client } from "@/types";
import type { Organization, Worker, WorkerInput } from "@/types/workforce";
import { WorkerForm } from "./WorkerForm";
import { WorkerLinkPanel } from "./WorkerLinkPanel";
import type { User } from "@/types";

interface Props {
  workers: Worker[];
  organizations: Organization[];
  clients: Client[];
  users: User[] | null;
  loading: boolean;
  error: string | null;
  canWrite: boolean;
  canLinkUser: boolean;
  canListUsers: boolean;
  onSave: (input: WorkerInput, editingId?: string) => Promise<void>;
  onLink: (workerId: string, userId: string) => Promise<void>;
  onDelete: (worker: Worker) => Promise<void>;
  onReload: () => void;
}

export function WorkersTab({
  workers,
  organizations,
  clients,
  users,
  loading,
  error,
  canWrite,
  canLinkUser,
  canListUsers,
  onSave,
  onLink,
  onDelete,
}: Props) {
  const [typeFilter, setTypeFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [search, setSearch] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Worker | null>(null);
  const [linking, setLinking] = useState<Worker | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const query = search.trim().toLowerCase();
  const filtered = workers.filter((worker) => {
    if (typeFilter && worker.worker_type !== typeFilter) return false;
    if (statusFilter && worker.status !== statusFilter) return false;
    if (query && !worker.name.toLowerCase().includes(query) && !worker.order_number.toLowerCase().includes(query)) return false;
    return true;
  });

  async function save(input: WorkerInput, editingId?: string) {
    setSubmitting(true);
    setActionError(null);
    try {
      await onSave(input, editingId);
      setFormOpen(false);
      setEditing(null);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Erro ao salvar pessoa.");
    } finally {
      setSubmitting(false);
    }
  }

  async function link(workerId: string, userId: string) {
    setSubmitting(true);
    setActionError(null);
    try {
      await onLink(workerId, userId);
      setLinking(null);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Erro ao vincular conta.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div style={{ display: "grid", gap: 14 }}>
      {canWrite && !formOpen && !linking && (
        <div className="form-actions" style={{ justifyContent: "flex-end" }}>
          <button type="button" className="btn-primary btn-sm" onClick={() => { setEditing(null); setActionError(null); setFormOpen(true); }}>+ Nova pessoa</button>
        </div>
      )}
      {formOpen && (
        <WorkerForm key={editing?.id ?? "new"} editing={editing} organizations={organizations} clients={clients} submitting={submitting} error={actionError} onSave={save} onCancel={() => { setFormOpen(false); setEditing(null); }} />
      )}
      {linking && canLinkUser && (
        <WorkerLinkPanel key={linking.id} worker={linking} workers={workers} users={users} canListUsers={canListUsers} submitting={submitting} error={actionError} onConfirm={link} onCancel={() => setLinking(null)} />
      )}
      <div className="fl">
        <input
          type="search"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Buscar por nome ou PES-XXXX..."
          style={{ minWidth: 220 }}
        />
        <select value={typeFilter} onChange={(e) => setTypeFilter(e.target.value)} style={{ maxWidth: 180 }}>
          <option value="">Todos os tipos</option>
          <option value="internal">Próprio</option>
          <option value="contractor">Terceirizado</option>
          <option value="client">Cliente</option>
        </select>
        <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} style={{ maxWidth: 160 }}>
          <option value="">Todos os status</option>
          <option value="active">Ativos</option>
          <option value="inactive">Inativos</option>
        </select>
      </div>
      <section className="card">
        <State loading={loading} error={error} empty={!loading && !error && filtered.length === 0} />
        {filtered.length > 0 && (
          <div className="tw"><table>
            <thead><tr><th>Nº Ordem</th><th>Nome / Cargo</th><th>Tipo</th><th>Empresa / Cliente</th><th>Login</th><th>Status</th>{(canWrite || canLinkUser) && <th>Ações</th>}</tr></thead>
            <tbody>{filtered.map((worker) => (
              <tr key={worker.id}>
                <td className="mono" style={{ fontWeight: 600 }}>{worker.order_number}</td>
                <td><div style={{ fontWeight: 500 }}>{worker.name}</div>{worker.job_title && <small style={{ color: "var(--mu)" }}>{worker.job_title}</small>}</td>
                <td><span className="badge">{{ internal: "Próprio", contractor: "Terceirizado", client: "Cliente" }[worker.worker_type]}</span></td>
                <td>{worker.organization_name || worker.client_name || "—"}</td>
                <td>{worker.user_id ? <span className="badge ok">{worker.linked_user_email || "Vinculado"}</span> : <small style={{ color: "var(--mu)" }}>Sem login</small>}</td>
                <td><span className={`badge ${worker.status}`}>{worker.status === "active" ? "Ativo" : "Inativo"}</span></td>
                {(canWrite || canLinkUser) && (
                  <td><div className="form-actions">
                    {canLinkUser && <button type="button" className="btn-secondary btn-sm" onClick={() => { setFormOpen(false); setLinking(worker); }}>{worker.user_id ? "Trocar login" : "Vincular login"}</button>}
                    {canWrite && <button type="button" className="btn-secondary btn-sm" onClick={() => { setLinking(null); setEditing(worker); setFormOpen(true); }}>Editar</button>}
                    {canWrite && <button type="button" className="btn-ghost btn-sm" onClick={() => void onDelete(worker)}>Excluir</button>}
                  </div></td>
                )}
              </tr>
            ))}</tbody>
          </table></div>
        )}
      </section>
    </div>
  );
}
