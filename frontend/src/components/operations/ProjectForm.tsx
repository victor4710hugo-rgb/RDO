"use client";

import { useState, type FormEvent } from "react";
import type {
  Client,
  Project,
  ProjectInput,
  ProjectStatus,
  WorkforceControlMode,
} from "@/types";

interface Props {
  clients: Client[];
  editing: Project | null;
  submitting: boolean;
  error: string | null;
  onSave: (input: ProjectInput, newClientName?: string) => Promise<void>;
  onCancel: () => void;
}

export default function ProjectForm({
  clients, editing, submitting, error, onSave, onCancel,
}: Props) {
  const [clientId, setClientId] = useState(editing?.client_id ?? clients[0]?.id ?? "__new__");
  const [newClientName, setNewClientName] = useState("");
  const [name, setName] = useState(editing?.name ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [mode, setMode] = useState<WorkforceControlMode>(editing?.workforce_control_mode ?? "both");
  const [status, setStatus] = useState<ProjectStatus>(editing?.status ?? "planned");
  const [startDate, setStartDate] = useState(editing?.start_date ?? "");
  const [endDate, setEndDate] = useState(editing?.end_date ?? "");

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    await onSave(
      {
        client_id: clientId === "__new__" ? "" : clientId,
        name: name.trim(),
        description: description.trim(),
        workforce_control_mode: mode,
        status,
        start_date: startDate || undefined,
        end_date: endDate || undefined,
      },
      clientId === "__new__" ? newClientName.trim() : undefined,
    );
  }

  return (
    <form onSubmit={handleSubmit} className="form-card">
      <h2>{editing ? `Editar projeto: ${editing.name}` : "Novo projeto"}</h2>
      <div className="grid two">
        <label className="field">
          Cliente
          <select value={clientId} onChange={(e) => setClientId(e.target.value)}>
            {clients.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            <option value="__new__">+ Cadastrar novo cliente...</option>
          </select>
        </label>
        <label className="field">
          Nome do projeto
          <input required value={name} onChange={(e) => setName(e.target.value)} />
        </label>
      </div>
      {clientId === "__new__" && (
        <label className="field">
          Nome do novo cliente
          <input required value={newClientName} onChange={(e) => setNewClientName(e.target.value)} placeholder="Razão social ou nome" />
        </label>
      )}
      <div className="grid two">
        <label className="field">
          Controle de efetivo
          <select value={mode} onChange={(e) => setMode(e.target.value as WorkforceControlMode)}>
            <option value="both">Misto (equipe ou individual)</option>
            <option value="aggregate">Agregado por equipe</option>
            <option value="individual">Individual por trabalhador</option>
          </select>
        </label>
        <label className="field">
          Status
          <select value={status} onChange={(e) => setStatus(e.target.value as ProjectStatus)}>
            <option value="planned">Planejado</option>
            <option value="in_progress">Em andamento</option>
            <option value="on_hold">Pausado</option>
            <option value="completed">Concluído</option>
            <option value="cancelled">Cancelado</option>
          </select>
        </label>
      </div>
      <div className="grid two">
        <label className="field">Início<input type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} /></label>
        <label className="field">Término previsto<input type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} /></label>
      </div>
      <label className="field">
        Descrição
        <textarea rows={2} value={description} onChange={(e) => setDescription(e.target.value)} />
      </label>
      {error && <p role="alert" className="alert alert-err">{error}</p>}
      <div className="form-actions">
        <button type="submit" disabled={submitting} className="btn-primary">{submitting ? "Salvando..." : "Salvar projeto"}</button>
        <button type="button" onClick={onCancel} className="btn-secondary">Cancelar</button>
      </div>
    </form>
  );
}
