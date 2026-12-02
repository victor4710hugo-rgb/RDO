"use client";

import { useState, type FormEvent } from "react";
import type {
  Activity,
  ActivityInput,
  ActivityStatus,
  Priority,
  WorkOrder,
} from "@/types";

interface Props {
  workOrders: WorkOrder[];
  editing: Activity | null;
  submitting: boolean;
  error: string | null;
  onSave: (input: ActivityInput) => Promise<void>;
  onCancel: () => void;
}

export default function ActivityForm({
  workOrders, editing, submitting, error, onSave, onCancel,
}: Props) {
  const [workOrderId, setWorkOrderId] = useState(editing?.work_order_id ?? workOrders[0]?.id ?? "");
  const [title, setTitle] = useState(editing?.title ?? "");
  const [description, setDescription] = useState(editing?.description ?? "");
  const [priority, setPriority] = useState<Priority>(editing?.priority ?? "medium");
  const [status, setStatus] = useState<ActivityStatus>(editing?.status ?? "pending");
  const [planned, setPlanned] = useState(String(editing?.planned_progress ?? 0));
  const [actual, setActual] = useState(String(editing?.actual_progress ?? 0));
  const [startDate, setStartDate] = useState(editing?.planned_start_date ?? "");
  const [endDate, setEndDate] = useState(editing?.planned_end_date ?? "");

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    await onSave({
      work_order_id: workOrderId,
      title: title.trim(),
      description: description.trim(),
      priority,
      status,
      planned_progress: Math.max(0, Math.min(100, Number(planned) || 0)),
      actual_progress: Math.max(0, Math.min(100, Number(actual) || 0)),
      planned_start_date: startDate || undefined,
      planned_end_date: endDate || undefined,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="form-card">
      <h2>{editing ? `Editar atividade: ${editing.title}` : "Nova Atividade"}</h2>
      <div className="grid two">
        <label className="field">
          Ordem de Serviço
          <select required value={workOrderId} onChange={(e) => setWorkOrderId(e.target.value)}>
            {workOrders.map((wo) => <option key={wo.id} value={wo.id}>{wo.number} · {wo.title}</option>)}
          </select>
        </label>
        <label className="field">
          Título da atividade
          <input required value={title} onChange={(e) => setTitle(e.target.value)} />
        </label>
      </div>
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
          <select value={status} onChange={(e) => setStatus(e.target.value as ActivityStatus)}>
            <option value="pending">Pendente</option>
            <option value="in_progress">Em andamento</option>
            <option value="blocked">Bloqueada</option>
            <option value="done">Concluída</option>
            <option value="cancelled">Cancelada</option>
          </select>
        </label>
      </div>
      <div className="grid two">
        <label className="field">Avanço planejado (%)<input type="number" min={0} max={100} value={planned} onChange={(e) => setPlanned(e.target.value)} /></label>
        <label className="field">Avanço real (%)<input type="number" min={0} max={100} value={actual} onChange={(e) => setActual(e.target.value)} /></label>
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
        <button type="submit" disabled={submitting || !workOrderId} className="btn-primary">{submitting ? "Salvando..." : "Salvar atividade"}</button>
        <button type="button" onClick={onCancel} className="btn-secondary">Cancelar</button>
      </div>
    </form>
  );
}
