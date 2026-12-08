"use client";

import { useEffect, useState, type FormEvent } from "react";
import { State } from "@/components/State";
import { formatIsoDate } from "@/lib/access";
import { ApiError } from "@/lib/api";
import { workforceService } from "@/services/workforce";
import type { TeamMember, Worker, WorkforceTeam } from "@/types/workforce";

interface Props {
  team: WorkforceTeam;
  workers: Worker[];
  canWrite: boolean;
  onClose: () => void;
}

export function TeamMembersPanel({ team, workers, canWrite, onClose }: Props) {
  const [members, setMembers] = useState<TeamMember[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [workerId, setWorkerId] = useState("");
  const [memberRole, setMemberRole] = useState("");
  const [startDate, setStartDate] = useState(() => new Date().toISOString().slice(0, 10));
  const [closingId, setClosingId] = useState<string | null>(null);
  const [closingBusy, setClosingBusy] = useState(false);

  const activeMemberWorkerIds = new Set(
    members.filter((m) => !m.end_date).map((m) => m.worker_id),
  );

  async function reload() {
    setLoading(true);
    setError(null);
    try {
      setMembers(await workforceService.listTeamMembers(team.id));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao carregar membros.");
    } finally {
      setLoading(false);
    }
  }

  async function add(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    try {
      await workforceService.addTeamMember(team.id, {
        worker_id: workerId,
        member_role: memberRole.trim() || undefined,
        start_date: startDate,
      });
      setWorkerId("");
      setMemberRole("");
      await reload();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao adicionar membro.");
    }
  }

  async function closeMember(member: TeamMember) {
    setError(null);
    setClosingBusy(true);
    try {
      await workforceService.closeTeamMember(team.id, member.id);
      setClosingId(null);
      await reload();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro ao encerrar vínculo.");
    } finally {
      setClosingBusy(false);
    }
  }

  useEffect(() => {
    let alive = true;
    workforceService
      .listTeamMembers(team.id)
      .then((items) => {
        if (alive) setMembers(items);
      })
      .catch((err: unknown) => {
        if (alive) {
          setError(err instanceof ApiError ? err.message : "Erro ao carregar membros.");
        }
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [team.id]);

  return (
    <section className="card">
      <h3 className="card-head">Membros · {team.name}<button type="button" className="btn-ghost btn-sm" onClick={onClose}>Fechar</button></h3>
      <div className="pad" style={{ display: "grid", gap: 12 }}>
        {canWrite && (
          <form onSubmit={add} style={{ display: "grid", gap: 10, gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))", alignItems: "end" }}>
            <label>Pessoa (PES-XXXX)
              <select value={workerId} onChange={(e) => setWorkerId(e.target.value)} required>
                <option value="">Selecione...</option>
                {workers.filter((worker) => worker.status === "active").map((worker) => {
                  const alreadyMember = activeMemberWorkerIds.has(worker.id);
                  return (
                    <option key={worker.id} value={worker.id} disabled={alreadyMember}>
                      {worker.order_number} · {worker.name}{alreadyMember ? " (já na equipe)" : ""}
                    </option>
                  );
                })}
              </select>
            </label>
            <label>Função<input value={memberRole} onChange={(e) => setMemberRole(e.target.value)} /></label>
            <label>Início<input type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} required /></label>
            <button type="submit" className="btn-primary btn-sm">+ Adicionar membro</button>
          </form>
        )}
        {error && <div role="alert" className="alert alert-err">{error}</div>}
        <State loading={loading} error={null} empty={!loading && members.length === 0} />
        {members.length > 0 && (
          <div className="tw"><table>
            <thead><tr><th>Matrícula</th><th>Pessoa</th><th>Função</th><th>Período</th>{canWrite && <th>Ações</th>}</tr></thead>
            <tbody>{members.map((member) => (
              <tr key={member.id}>
                <td className="mono">{member.order_number}</td>
                <td>{member.worker_name}</td>
                <td>{member.member_role || member.job_title || "—"}</td>
                <td>{formatIsoDate(member.start_date)} → {member.end_date ? formatIsoDate(member.end_date) : "Vigente"}</td>
                {canWrite && (
                  <td>
                    {member.end_date ? (
                      <span className="badge">Histórico</span>
                    ) : closingId === member.id ? (
                      <div className="form-actions">
                        <button type="button" className="btn-danger btn-sm" disabled={closingBusy} onClick={() => void closeMember(member)}>Confirmar</button>
                        <button type="button" className="btn-ghost btn-sm" disabled={closingBusy} onClick={() => setClosingId(null)}>Cancelar</button>
                      </div>
                    ) : (
                      <button type="button" className="btn-secondary btn-sm" onClick={() => setClosingId(member.id)}>Encerrar vínculo</button>
                    )}
                  </td>
                )}
              </tr>
            ))}</tbody>
          </table></div>
        )}
      </div>
    </section>
  );
}
