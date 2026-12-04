"use client";

import { useState, type FormEvent } from "react";
import { State } from "@/components/State";
import { ApiError } from "@/lib/api";
import { workforceService } from "@/services/workforce";
import type {
  CatalogStatus,
  Organization,
  OrganizationInput,
  OrganizationType,
} from "@/types/workforce";

interface Props {
  organizations: Organization[];
  loading: boolean;
  error: string | null;
  canWrite: boolean;
  onReload: () => void;
}

export function OrganizationsTab({ organizations, loading, error, canWrite, onReload }: Props) {
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Organization | null>(null);
  const [name, setName] = useState("");
  const [orgType, setOrgType] = useState<OrganizationType>("contractor");
  const [document, setDocument] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [status, setStatus] = useState<CatalogStatus>("active");
  const [saving, setSaving] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  function openForm(target: Organization | null) {
    setEditing(target);
    setName(target?.name ?? "");
    setOrgType(target?.organization_type ?? "contractor");
    setDocument(target?.document ?? "");
    setEmail(target?.email ?? "");
    setPhone(target?.phone ?? "");
    setStatus(target?.status ?? "active");
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setActionError(null);
    try {
      const payload: OrganizationInput = {
        name: name.trim(),
        organization_type: orgType,
        document: document.trim() || undefined,
        email: email.trim() || undefined,
        phone: phone.trim() || undefined,
        status,
      };
      if (editing) await workforceService.updateOrganization(editing.id, payload);
      else await workforceService.createOrganization(payload);
      setFeedback(editing ? `Empresa "${payload.name}" atualizada.` : `Empresa "${payload.name}" cadastrada.`);
      setFormOpen(false);
      setEditing(null);
      onReload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao salvar empresa.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div style={{ display: "grid", gap: 14 }}>
      <div className="form-actions" style={{ justifyContent: "space-between" }}>
        <small style={{ color: "var(--mu)" }}>Empresas próprias e terceirizadas.</small>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary btn-sm" onClick={() => openForm(null)}>+ Nova empresa</button>
        )}
      </div>
      {feedback && <div role="status" className="alert alert-ok">{feedback}</div>}
      {formOpen && (
        <form onSubmit={handleSubmit} className="card">
          <h3 className="card-head">{editing ? `Editar empresa: ${editing.name}` : "Nova empresa"}</h3>
          <div className="pad" style={{ display: "grid", gap: 10 }}>
            <div style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))" }}>
              <label>Nome<input required value={name} onChange={(e) => setName(e.target.value)} /></label>
              <label>Tipo
                <select value={orgType} onChange={(e) => setOrgType(e.target.value as OrganizationType)}>
                  <option value="internal">Operação Própria</option>
                  <option value="contractor">Terceirizada</option>
                </select>
              </label>
              <label>Documento<input value={document} onChange={(e) => setDocument(e.target.value)} /></label>
              <label>E-mail<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} /></label>
              <label>Telefone<input value={phone} onChange={(e) => setPhone(e.target.value)} /></label>
              {editing && (
                <label>Status
                  <select value={status} onChange={(e) => setStatus(e.target.value as CatalogStatus)}>
                    <option value="active">Ativa</option>
                    <option value="inactive">Inativa</option>
                  </select>
                </label>
              )}
            </div>
            {actionError && <div role="alert" className="alert alert-err">{actionError}</div>}
            <div className="form-actions">
              <button type="submit" className="btn-primary" disabled={saving}>{saving ? "Salvando..." : "Salvar empresa"}</button>
              <button type="button" className="btn-secondary" onClick={() => setFormOpen(false)}>Cancelar</button>
            </div>
          </div>
        </form>
      )}
      <section className="card">
        <State loading={loading} error={error} empty={!loading && !error && organizations.length === 0} />
        {organizations.length > 0 && (
          <div className="tw">
            <table>
              <thead><tr><th>Empresa</th><th>Tipo</th><th>Documento</th><th>Contato</th><th>Status</th>{canWrite && <th>Ações</th>}</tr></thead>
              <tbody>{organizations.map((item) => (
                <tr key={item.id}>
                  <td style={{ fontWeight: 600 }}>{item.name}</td>
                  <td><span className="badge">{item.organization_type === "internal" ? "Própria" : "Terceirizada"}</span></td>
                  <td className="mono">{item.document || "—"}</td>
                  <td>{item.email || item.phone || "—"}</td>
                  <td><span className={`badge ${item.status}`}>{item.status === "active" ? "Ativa" : "Inativa"}</span></td>
                  {canWrite && <td><button type="button" className="btn-secondary btn-sm" onClick={() => openForm(item)}>Editar</button></td>}
                </tr>
              ))}</tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
