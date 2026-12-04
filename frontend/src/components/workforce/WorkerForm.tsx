"use client";

import { useState, type FormEvent } from "react";
import type { Client } from "@/types";
import type {
  CatalogStatus,
  Organization,
  Worker,
  WorkerInput,
  WorkerType,
} from "@/types/workforce";

interface Props {
  editing: Worker | null;
  organizations: Organization[];
  clients: Client[];
  submitting: boolean;
  error: string | null;
  onSave: (input: WorkerInput, editingId?: string) => Promise<void>;
  onCancel: () => void;
}

export function WorkerForm({
  editing,
  organizations,
  clients,
  submitting,
  error,
  onSave,
  onCancel,
}: Props) {
  const [name, setName] = useState(editing?.name ?? "");
  const [workerType, setWorkerType] = useState<WorkerType>(editing?.worker_type ?? "internal");
  const [organizationId, setOrganizationId] = useState(editing?.organization_id ?? organizations[0]?.id ?? "");
  const [clientId, setClientId] = useState(editing?.client_id ?? clients[0]?.id ?? "");
  const [document, setDocument] = useState(editing?.document ?? "");
  const [jobTitle, setJobTitle] = useState(editing?.job_title ?? "");
  const [status, setStatus] = useState<CatalogStatus>(editing?.status ?? "active");
  const [localError, setLocalError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLocalError(null);
    if (!name.trim()) {
      setLocalError("Nome da pessoa é obrigatório.");
      return;
    }
    if (workerType === "client" && !clientId) {
      setLocalError("Selecione o cliente para representante de cliente.");
      return;
    }
    if (workerType !== "client" && !organizationId) {
      setLocalError("Selecione a empresa para pessoa própria ou terceirizada.");
      return;
    }
    await onSave({
      name: name.trim(),
      worker_type: workerType,
      organization_id: workerType === "client" ? null : organizationId,
      client_id: workerType === "client" ? clientId : null,
      document: document.trim() || undefined,
      job_title: jobTitle.trim() || undefined,
      status,
    }, editing?.id);
  }

  return (
    <form onSubmit={handleSubmit} className="card" style={{ marginBottom: 16 }}>
      <h3 className="card-head">
        {editing ? `Editar pessoa · ${editing.order_number}` : "Nova pessoa · Matrícula automática PES-XXXX"}
      </h3>
      <div className="pad" style={{ display: "grid", gap: 12 }}>
        <div style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(210px, 1fr))" }}>
          <label>Nome completo<input required value={name} onChange={(e) => setName(e.target.value)} /></label>
          <label>Tipo de vínculo
            <select value={workerType} onChange={(e) => setWorkerType(e.target.value as WorkerType)}>
              <option value="internal">Próprio (Interno)</option>
              <option value="contractor">Terceirizado</option>
              <option value="client">Representante de Cliente</option>
            </select>
          </label>
          {workerType === "client" ? (
            <label>Cliente contratante
              <select value={clientId} onChange={(e) => setClientId(e.target.value)} required>
                <option value="">Selecione...</option>
                {clients.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </label>
          ) : (
            <label>Empresa (Organização)
              <select value={organizationId} onChange={(e) => setOrganizationId(e.target.value)} required>
                <option value="">Selecione...</option>
                {organizations.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name} ({item.organization_type === "internal" ? "Própria" : "Terceirizada"})
                  </option>
                ))}
              </select>
            </label>
          )}
          <label>Cargo / Função<input value={jobTitle} onChange={(e) => setJobTitle(e.target.value)} /></label>
          <label>Documento (CPF / Matrícula)<input value={document} onChange={(e) => setDocument(e.target.value)} /></label>
          {editing && (
            <label>Status
              <select value={status} onChange={(e) => setStatus(e.target.value as CatalogStatus)}>
                <option value="active">Ativo</option>
                <option value="inactive">Inativo</option>
              </select>
            </label>
          )}
        </div>
        {(localError || error) && <div role="alert" className="alert alert-err">{localError ?? error}</div>}
        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? "Salvando..." : editing ? "Salvar alterações" : "Cadastrar pessoa"}
          </button>
          <button type="button" className="btn-secondary" onClick={onCancel}>Cancelar</button>
        </div>
      </div>
    </form>
  );
}
