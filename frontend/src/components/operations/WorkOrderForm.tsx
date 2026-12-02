"use client";

import { useState, type FormEvent } from "react";
import type {
  Priority,
  Project,
  WorkOrder,
  WorkOrderInput,
  WorkOrderStatus,
} from "@/types";

interface Props {
  projects: Project[];
  editing: WorkOrder | null;
  submitting: boolean;
  error: string | null;
  onSave: (input: WorkOrderInput) => Promise<void>;
  onCancel: () => void;
}

export default function WorkOrderForm({
  projects, editing, submitting, error, onSave, onCancel,
}: Props) {
  const [projectId, setProjectId] = useState(editing?.project_id ?? projects[0]?.id ?? "");
  const [number, setNumber] = useState(editing?.number ?? "");
  const [title, setTitle] = useState(editing?.title ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [priority, setPriority] = useState<Priority>(editing?.priority ?? "medium");
  const [status, setStatus] = useState<WorkOrderStatus>(editing?.status ?? "planned");
  const [startDate, setStartDate] = useState(editing?.planned_start_date ?? "");
  const [endDate, setEndDate] = useState(editing?.planned_end_date ?? "");

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    await onSave({
      project_id: projectId,
      number: number.trim(),
      title: title.trim(),
      description: description.trim(),
      priority,
      status,
      planned_start_date: startDate || undefined,
      planned_end_date: endDate || undefined,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="form-card">
      <h2>{editing ? `Editar OS ${editing.number}` : "Nova Ordem de Serviço"}</h2>
      <div className="grid two">
        <label className="field">
          Projeto
          <select required value={projectId} onChange={(e) => setProjectId(e.target.value)}>
            {projects.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
          </select>
        </label>
        <label className="field">
          Número da OS
          <input required value={number} onChange={(e) => setNumber(e.target.value)} placeholder="ex.: OS-2026-002" />
        </label>
      </div>
      <label className="field">
        Título
        <input required value={title} onChange={(e) => setTitle(e.target.value)} />
      </label>
      <div className="grid two">
        <label className="field">
          Prioridade
          <select value={priority} onChange={(e) => setPriority(e.target.value as Priority)}>
            <option value="low">Baixa</option>
            <option value="medium">Média</option>
            <option value="high">Alta</option>
            <option value="critical">Crítica</option>
          </select>
        </label>
        <label className="field">
          Status
          <select value={status} onChange={(e) => setStatus(e.target.value as WorkOrderStatus)}>
            <option value="draft">Rascunho</option>
            <option value="planned">Planejada</option>
            <option value="in_progress">Em andamento</option>
            <option value="blocked">Bloqueada</option>
            <option value="completed">Concluída</option>
            <option value="cancelled">Cancelada</option>
          </select>
        </label>
      </div>
      <div className="grid two">
        <label className="field">Início planejado<input type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} /></label>
        <label className="field">Fim planejado<input type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} /></label>
      </div>
      <label className="field">
        Descrição
        <textarea rows={2} value={description} onChange={(e) => setDescription(e.target.value)} />
      </label>
      {error && <p role="alert" className="alert alert-err">{error}</p>}
      <div className="form-actions">
        <button type="submit" disabled={submitting || !projectId} className="btn-primary">{submitting ? "Salvando..." : "Salvar OS"}</button>
        <button type="button" onClick={onCancel} className="btn-secondary">Cancelar</button>
      </div>
    </form>
  );
}
