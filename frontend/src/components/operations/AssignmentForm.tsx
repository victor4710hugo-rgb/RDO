"use client";

import { useState, type FormEvent } from "react";
import { ApiError } from "@/lib/api";
import { assignmentsService } from "@/services/assignments";
import type {
  Assignment,
  AssignmentRole,
  AssignmentTargetType,
} from "@/types/assignment";
import type { Worker, WorkforceTeam } from "@/types/workforce";

interface AssignmentFormProps {
  targetType: AssignmentTargetType;
  targetId: string;
  workers: Worker[];
  teams: WorkforceTeam[];
  existingAssignments: Assignment[];
  canReadTeams?: boolean;
  catalogError?: string | null;
  onSaved: () => void;
}

export function AssignmentForm({
  targetType,
  targetId,
  workers,
  teams,
  existingAssignments,
  canReadTeams = true,
  catalogError = null,
  onSaved,
}: AssignmentFormProps) {
  const [kind, setKind] = useState<"worker" | "team">("worker");
  const [workerId, setWorkerId] = useState("");
  const [teamId, setTeamId] = useState("");
  const [role, setRole] = useState<AssignmentRole>("executor");
  const [startDate, setStartDate] = useState(() => new Date().toISOString().slice(0, 10));
  const [endDate, setEndDate] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function allocatedIdsForRole(targetRole: AssignmentRole) {
    const workerIds = new Set<string>();
    const teamIds = new Set<string>();
    for (const a of existingAssignments) {
      if (!a.is_active || a.assignment_role !== targetRole) continue;
      if (a.worker_id) workerIds.add(a.worker_id);
      if (a.team_id) teamIds.add(a.team_id);
    }
    return { workerIds, teamIds };
  }

  const { workerIds: activeSameRoleWorkerIds, teamIds: activeSameRoleTeamIds } =
    allocatedIdsForRole(role);

  function handleRoleChange(nextRole: AssignmentRole) {
    setRole(nextRole);
    setError(null);
    const nextAllocated = allocatedIdsForRole(nextRole);
    if (workerId && nextAllocated.workerIds.has(workerId)) {
      setWorkerId("");
    }
    if (teamId && nextAllocated.teamIds.has(teamId)) {
      setTeamId("");
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    if (kind === "team" && !canReadTeams) {
      setError("Sem permissão rdo.read para alocar equipes.");
      return;
    }
    if (kind === "worker" && activeSameRoleWorkerIds.has(workerId)) {
      setError("Esta pessoa já possui vínculo vigente neste papel.");
      return;
    }
    if (kind === "team" && activeSameRoleTeamIds.has(teamId)) {
      setError("Esta equipe já possui vínculo vigente neste papel.");
      return;
    }
    if (endDate && startDate && endDate < startDate) {
      setError("A data final não pode ser anterior à data inicial.");
      return;
    }
    setSubmitting(true);
    try {
      await assignmentsService.create(targetType, targetId, {
        worker_id: kind === "worker" ? workerId : null,
        team_id: kind === "team" ? teamId : null,
        assignment_role: role,
        start_date: startDate || undefined,
        end_date: endDate || undefined,
      });
      setWorkerId("");
      setTeamId("");
      setEndDate("");
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao criar alocação.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} style={{ display: "grid", gap: 10 }}>
      {(error || catalogError) && (
        <div role="alert" className="alert alert-err">
          {error ?? catalogError}
        </div>
      )}
      <div style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(175px, 1fr))" }}>
        <label>Alocar por
          <select value={kind} onChange={(event) => setKind(event.target.value as "worker" | "team")}>
            <option value="worker">Pessoa (PES-XXXX)</option>
            <option value="team" disabled={!canReadTeams}>
              Equipe{!canReadTeams ? " (sem permissão rdo.read)" : ""}
            </option>
          </select>
        </label>
        {kind === "worker" ? (
          <label>Pessoa
            <select value={workerId} onChange={(event) => setWorkerId(event.target.value)} required>
              <option value="">Selecione...</option>
              {workers.filter((worker) => worker.status === "active").map((worker) => {
                const alreadyAllocated = activeSameRoleWorkerIds.has(worker.id);
                return (
                  <option key={worker.id} value={worker.id} disabled={alreadyAllocated}>
                    {worker.order_number} · {worker.name}{alreadyAllocated ? " (já alocado)" : ""}
                  </option>
                );
              })}
            </select>
          </label>
        ) : (
          <label>Equipe
            <select value={teamId} onChange={(event) => setTeamId(event.target.value)} required>
              <option value="">Selecione...</option>
              {teams.filter((team) => team.status === "active").map((team) => {
                const alreadyAllocated = activeSameRoleTeamIds.has(team.id);
                return (
                  <option key={team.id} value={team.id} disabled={alreadyAllocated}>
                    {team.name}{alreadyAllocated ? " (já alocada)" : ""}
                  </option>
                );
              })}
            </select>
          </label>
        )}
        <label>Papel na frente
          <select value={role} onChange={(event) => handleRoleChange(event.target.value as AssignmentRole)}>
            <option value="executor">Executor</option>
            <option value="leader">Líder Titular</option>
            <option value="co_leader">Colíder (Substituto/Apoio)</option>
            <option value="inspector">Fiscal</option>
          </select>
        </label>
        <label>Início
          <input type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} />
        </label>
        <label>Término (opcional)
          <input type="date" min={startDate || undefined} value={endDate} onChange={(event) => setEndDate(event.target.value)} />
        </label>
      </div>
      <div className="form-actions" style={{ justifyContent: "space-between" }}>
        <small style={{ color: "var(--mu)" }}>Em branco: vínculo contínuo até a conclusão.</small>
        <button type="submit" className="btn-primary btn-sm" disabled={submitting}>
          {submitting ? "Salvando..." : "+ Adicionar alocação"}
        </button>
      </div>
    </form>
  );
}