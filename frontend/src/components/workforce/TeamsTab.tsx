"use client";

import { useState, type FormEvent } from "react";
import { State } from "@/components/State";
import { ApiError } from "@/lib/api";
import { workforceService } from "@/services/workforce";
import type { Organization, OrganizationType, Worker, WorkforceTeam } from "@/types/workforce";
import { TeamMembersPanel } from "./TeamMembersPanel";

interface Props {
  teams: WorkforceTeam[];
  organizations: Organization[];
  workers: Worker[];
  loading: boolean;
  error: string | null;
  canWrite: boolean;
  onReload: () => void;
}

export function TeamsTab({ teams, organizations, workers, loading, error, canWrite, onReload }: Props) {
  const [formOpen, setFormOpen] = useState(false);
  const [selected, setSelected] = useState<WorkforceTeam | null>(null);
  const [editing, setEditing] = useState<WorkforceTeam | null>(null);
  const [name, setName] = useState("");
  const [teamType, setTeamType] = useState<OrganizationType>("internal");
  const [organizationId, setOrganizationId] = useState(organizations[0]?.id ?? "");
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setActionError(null);
    try {
      const input = {
        name: name.trim(),
        team_type: teamType,
        organization_id: organizationId || null,
        description: description.trim() || undefined,
      };
      if (editing) await workforceService.updateTeam(editing.id, input);
      else await workforceService.createTeam(input);
      setName("");
      setDescription("");
      setFormOpen(false);
      setEditing(null);
      onReload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao criar equipe.");
    } finally {
      setSaving(false);
    }
  }

  function openEdit(team: WorkforceTeam) {
    setEditing(team);
    setName(team.name);
    setTeamType(team.team_type);
    setOrganizationId(team.organization_id ?? "");
    setDescription(team.description ?? "");
    setActionError(null);
    setFormOpen(true);
  }

  async function deleteTeam(team: WorkforceTeam) {
    if (!window.confirm(`Inativar a equipe ${team.name}?`)) return;
    setActionError(null);
    try {
      await workforceService.deleteTeam(team.id);
      onReload();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Erro ao inativar equipe.");
    }
  }

  return (
    <div style={{ display: "grid", gap: 14 }}>
      <div className="form-actions" style={{ justifyContent: "space-between" }}>
        <small style={{ color: "var(--mu)" }}>A equipe vigente amplia o escopo operacional de seus membros.</small>
        {canWrite && !formOpen && (
          <button type="button" className="btn-primary btn-sm" onClick={() => { setEditing(null); setName(""); setDescription(""); setFormOpen(true); }}>+ Nova equipe</button>
        )}
      </div>
      {actionError && <div role="alert" className="alert alert-err">{actionError}</div>}
      {formOpen && (
        <form onSubmit={handleCreate} className="card">
          <h3 className="card-head">{editing ? `Editar equipe: ${editing.name}` : "Nova equipe de campo"}</h3>
          <div className="pad" style={{ display: "grid", gap: 10 }}>
            <div style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))" }}>
              <label>Nome da equipe<input required value={name} onChange={(e) => setName(e.target.value)} /></label>
              <label>Tipo
                <select value={teamType} onChange={(e) => setTeamType(e.target.value as OrganizationType)}>
                  <option value="internal">Própria</option>
                  <option value="contractor">Terceirizada</option>
                </select>
              </label>
              <label>Empresa
                <select value={organizationId} onChange={(e) => setOrganizationId(e.target.value)}>
                  <option value="">Opcional</option>
                  {organizations.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                </select>
              </label>
              <label>Descrição<input value={description} onChange={(e) => setDescription(e.target.value)} /></label>
            </div>
            <div className="form-actions">
              <button type="submit" className="btn-primary" disabled={saving}>{saving ? "Salvando..." : editing ? "Salvar equipe" : "Criar equipe"}</button>
              <button type="button" className="btn-secondary" onClick={() => { setFormOpen(false); setEditing(null); }}>Cancelar</button>
            </div>
          </div>
        </form>
      )}
      <section className="card">
        <State loading={loading} error={error} empty={!loading && !error && teams.length === 0} />
        {teams.length > 0 && (
          <div className="tw"><table>
            <thead><tr><th>Equipe</th><th>Tipo</th><th>Descrição</th><th>Ações</th></tr></thead>
            <tbody>{teams.map((team) => (
              <tr key={team.id}>
                <td style={{ fontWeight: 600 }}>{team.name}</td>
                <td><span className="badge">{team.team_type === "internal" ? "Própria" : "Terceirizada"}</span></td>
                <td>{team.description || "—"}</td>
                <td>
                  <div className="form-actions">
                    <button type="button" className="btn-secondary btn-sm" onClick={() => setSelected(team)}>Ver membros</button>
                    {canWrite && <button type="button" className="btn-secondary btn-sm" onClick={() => openEdit(team)}>Editar</button>}
                    {canWrite && <button type="button" className="btn-ghost btn-sm" onClick={() => void deleteTeam(team)}>Inativar</button>}
                  </div>
                </td>
              </tr>
            ))}</tbody>
          </table></div>
        )}
      </section>
      {selected && (
        <TeamMembersPanel team={selected} workers={workers} canWrite={canWrite} onClose={() => setSelected(null)} />
      )}
    </div>
  );
}
