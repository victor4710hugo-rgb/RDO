"use client";

import { useState, type FormEvent } from "react";
import { ApiError } from "@/lib/api";
import { isNetworkError, queueFieldReportOffline } from "@/lib/sync-engine";
import { rdoService } from "@/services/rdo";
import { RdoOccurrencesSection } from "./RdoOccurrencesSection";
import { RdoTeamsSection } from "./RdoTeamsSection";
import { RdoWorkOrdersSection } from "./RdoWorkOrdersSection";
import { SafetyChecklist } from "./SafetyChecklist";
import type {
  Activity,
  ChecklistAnswerValue,
  ChecklistTemplate,
  FieldReport,
  FieldReportActivity,
  FieldReportChecklistAnswer,
  FieldReportOccurrence,
  FieldReportStatus,
  FieldReportTeam,
  FieldReportWorkOrder,
  MachineCondition,
  Project,
  Team,
  WorkOrder,
} from "@/types";

const fieldStyle = { width: "100%", padding: 8, marginTop: 4 };

interface RdoFormProps {
  editingReport: FieldReport | null;
  projects: Project[];
  workOrders: WorkOrder[];
  activities: Activity[];
  teamsCatalog: Team[];
  checklistTemplate: ChecklistTemplate | null;
  selectedProjectId: string;
  suggestedNumber: string;
  onProjectChange: (projectId: string) => void;
  onCancelEdit: () => void;
  onSaved: (message: string) => void;
}

export function RdoForm({
  editingReport, projects, workOrders, activities, teamsCatalog, checklistTemplate,
  selectedProjectId, suggestedNumber, onProjectChange, onCancelEdit, onSaved,
}: RdoFormProps) {
  const isEditing = editingReport !== null;
  const [customNumber, setCustomNumber] = useState<string | null>(editingReport?.report_number ?? null);
  const [reportDate, setReportDate] = useState(editingReport?.report_date ?? new Date().toISOString().slice(0, 10));
  const [area, setArea] = useState(editingReport?.area ?? "");
  const [weather, setWeather] = useState(editingReport?.weather_condition || "Ensolarado");
  const [shiftStart, setShiftStart] = useState(editingReport?.shift_start ?? "07:00");
  const [shiftEnd, setShiftEnd] = useState(editingReport?.shift_end ?? "17:00");
  const [machineCondition, setMachineCondition] = useState<MachineCondition>(editingReport?.machine_condition ?? "operational");
  const [generalNotes, setGeneralNotes] = useState(editingReport?.general_notes ?? "");
  const [nextShift, setNextShift] = useState(editingReport?.next_shift_instructions ?? "");
  const [selectedWos, setSelectedWos] = useState<FieldReportWorkOrder[]>(editingReport?.work_orders ?? []);
  const [selectedTeams, setSelectedTeams] = useState<FieldReportTeam[]>(editingReport?.teams ?? []);
  const [selectedActs, setSelectedActs] = useState<FieldReportActivity[]>(editingReport?.activities ?? []);
  const [occurrences, setOccurrences] = useState<FieldReportOccurrence[]>(editingReport?.occurrences ?? []);
  const [answers, setAnswers] = useState<FieldReportChecklistAnswer[]>(editingReport?.checklist?.answers ?? []);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const reportNumber = customNumber ?? suggestedNumber;
  const projectWorkOrders = workOrders.filter((w) => w.project_id === selectedProjectId);

  function toggleWorkOrder(woId: string) {
    setSelectedWos((prev) =>
      prev.some((w) => w.work_order_id === woId)
        ? prev.filter((w) => w.work_order_id !== woId)
        : [...prev, { work_order_id: woId }],
    );
  }

  function updateActivity(actId: string, patch: Partial<FieldReportActivity>) {
    setSelectedActs((prev) => {
      const exists = prev.some((a) => a.activity_id === actId);
      if (!exists) return [...prev, { activity_id: actId, status: "in_progress", ...patch }];
      return prev.map((a) => (a.activity_id === actId ? { ...a, ...patch } : a));
    });
  }

  function updateChecklist(itemId: string, answer: ChecklistAnswerValue) {
    setAnswers((prev) => {
      const exists = prev.some((a) => a.checklist_item_id === itemId);
      if (!exists) return [...prev, { checklist_item_id: itemId, answer }];
      return prev.map((a) => (a.checklist_item_id === itemId ? { ...a, answer } : a));
    });
  }

  async function persist(status: FieldReportStatus) {
    if (!selectedProjectId || !reportNumber.trim()) return;
    setSaving(true);
    setError(null);
    const reportPayload = {
      id: editingReport?.id ?? crypto.randomUUID(),
      project_id: selectedProjectId,
      report_number: reportNumber.trim(),
      report_date: reportDate,
      area: area.trim(),
      weather_condition: weather,
      shift_start: shiftStart,
      shift_end: shiftEnd,
      machine_condition: machineCondition,
      general_notes: generalNotes.trim(),
      next_shift_instructions: nextShift.trim(),
      status,
      version: editingReport?.version ?? 1,
      work_orders: selectedWos,
      teams: selectedTeams,
      activities: selectedActs,
      occurrences: occurrences.filter((o) => o.title.trim() && o.description.trim()),
      checklist: checklistTemplate ? { template_id: checklistTemplate.id, answers } : undefined,
    };

    try {
      const saved = await rdoService.save(reportPayload);
      onSaved(`RDO ${saved.report_number} (${status === "draft" ? "rascunho" : "enviado"}) salvo com sucesso.`);
    } catch (err) {
      if (isNetworkError(err)) {
        await queueFieldReportOffline(reportPayload, isEditing ? "update" : "create");
        onSaved(`Sem conexão: RDO ${reportPayload.report_number} salvo offline na fila local para sincronização.`);
        return;
      }
      setError(err instanceof ApiError ? err.message : "Erro ao salvar RDO.");
    } finally {
      setSaving(false);
    }
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    void persist("submitted");
  }

  return (
    <form onSubmit={handleSubmit} className="glass" style={{ padding: 16, marginBottom: 16 }}>
      <h2 className="section-title" style={{ marginTop: 0 }}>
        {isEditing ? `Editar RDO ${editingReport.report_number} (v${editingReport.version})` : "Novo RDO"}
      </h2>
      <div style={{ display: "grid", gap: 10 }}>
        <div className="grid two">
          <label>
            Projeto
            <select value={selectedProjectId} disabled={isEditing} onChange={(e) => { onProjectChange(e.target.value); setCustomNumber(null); setSelectedWos([]); }} required style={fieldStyle}>
              {projects.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
          </label>
          <label>
            Área / Frente
            <input value={area} onChange={(e) => setArea(e.target.value)} placeholder="ex.: Subestação Norte" style={fieldStyle} />
          </label>
        </div>
        <div className="grid two">
          <label>Número do RDO<input value={reportNumber} onChange={(e) => setCustomNumber(e.target.value)} required style={fieldStyle} /></label>
          <label>Data<input type="date" value={reportDate} onChange={(e) => setReportDate(e.target.value)} required style={fieldStyle} /></label>
        </div>
        <div className="grid two">
          <label>
            Clima
            <select value={weather} onChange={(e) => setWeather(e.target.value)} style={fieldStyle}>
              <option value="Ensolarado">Ensolarado</option>
              <option value="Nublado">Nublado</option>
              <option value="Chuvoso">Chuvoso</option>
            </select>
          </label>
          <label>
            Condição de máquinas
            <select value={machineCondition} onChange={(e) => setMachineCondition(e.target.value as MachineCondition)} style={fieldStyle}>
              <option value="operational">Operacional</option>
              <option value="partially_operational">Parcialmente operacional</option>
              <option value="blocked">Bloqueada</option>
            </select>
          </label>
        </div>
        <div className="grid two">
          <label>Início do turno<input type="time" value={shiftStart} onChange={(e) => setShiftStart(e.target.value)} style={fieldStyle} /></label>
          <label>Fim do turno<input type="time" value={shiftEnd} onChange={(e) => setShiftEnd(e.target.value)} style={fieldStyle} /></label>
        </div>
        <label>Observações gerais<textarea rows={2} value={generalNotes} onChange={(e) => setGeneralNotes(e.target.value)} style={fieldStyle} /></label>
        <label>Instruções próximo turno<textarea rows={2} value={nextShift} onChange={(e) => setNextShift(e.target.value)} style={fieldStyle} /></label>
      </div>

      <RdoWorkOrdersSection workOrders={projectWorkOrders} activities={activities} selectedWorkOrders={selectedWos} selectedActivities={selectedActs} onToggleWorkOrder={toggleWorkOrder} onUpdateActivity={updateActivity} />
      <RdoTeamsSection teamsCatalog={teamsCatalog} entries={selectedTeams} onChange={setSelectedTeams} />
      <RdoOccurrencesSection occurrences={occurrences} onChange={setOccurrences} />
      <SafetyChecklist template={checklistTemplate} answers={answers} onChange={updateChecklist} />

      {error && <p role="alert" className="alert alert-err">{error}</p>}
      <div className="form-actions">
        <button type="submit" disabled={saving || !selectedProjectId} className="btn-primary">{saving ? "Salvando..." : "Enviar RDO"}</button>
        <button type="button" disabled={saving || !selectedProjectId} className="btn-secondary" onClick={() => void persist("draft")}>Salvar rascunho</button>
        <button type="button" className="btn-ghost" onClick={onCancelEdit}>{isEditing ? "Cancelar edição" : "Cancelar"}</button>
      </div>
    </form>
  );
}
