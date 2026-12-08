"use client";

import { useState, type FormEvent } from "react";
import type { User } from "@/types";
import type { Worker } from "@/types/workforce";

interface WorkerLinkPanelProps {
  worker: Worker;
  workers: Worker[];
  users: User[] | null;
  canListUsers: boolean;
  submitting: boolean;
  error: string | null;
  onConfirm: (workerId: string, userId: string) => Promise<void>;
  onCancel: () => void;
}

// Painel exclusivo para admin/gerente vincular uma matrícula PES-XXXX a um login (`user_id`).
// Garante unicidade visual (impedindo seleção de usuário já ligado a outro worker) e
// oferece fallback por ID caso um gerente sem permissão `users.manage` precise vincular.
export function WorkerLinkPanel({
  worker,
  workers,
  users,
  canListUsers,
  submitting,
  error,
  onConfirm,
  onCancel,
}: WorkerLinkPanelProps) {
  const [selectedUserId, setSelectedUserId] = useState(worker.user_id ?? "");
  const [localError, setLocalError] = useState<string | null>(null);

  // Mapa `user_id -> order_number` para impedir conflito 409 antes do envio.
  const linkedByUser = new Map<string, string>();
  for (const w of workers) {
    if (w.user_id && w.id !== worker.id) {
      linkedByUser.set(w.user_id, w.order_number);
    }
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLocalError(null);
    const trimmed = selectedUserId.trim();
    if (!trimmed) {
      setLocalError("Selecione ou informe o usuário de login para vincular.");
      return;
    }
    await onConfirm(worker.id, trimmed);
  }

  return (
    <form onSubmit={handleSubmit} className="card" style={{ marginBottom: 16 }}>
      <h3 className="card-head">
        Vincular conta de login · <span className="mono">{worker.order_number}</span>
        <span>{worker.name}</span>
      </h3>
      <div className="pad" style={{ display: "grid", gap: 12 }}>
        <p style={{ margin: 0, color: "var(--mu)", fontSize: 13 }}>
          Ao vincular esta pessoa a uma conta de acesso, o usuário passará a visualizar
          apenas os projetos, OS e atividades onde{" "}
          <span className="mono">{worker.order_number}</span> (ou sua equipe ativa)
          estiver alocado. Cada conta só pode ser vinculada a uma única pessoa.
        </p>

        {canListUsers && users ? (
          <label>
            Usuário do sistema
            <select
              value={selectedUserId}
              onChange={(e) => setSelectedUserId(e.target.value)}
              required
            >
              <option value="">Selecione uma conta...</option>
              {users.map((u) => {
                const takenBy = linkedByUser.get(u.id);
                return (
                  <option key={u.id} value={u.id} disabled={Boolean(takenBy)}>
                    {u.name} ({u.email}) · {u.role}
                    {takenBy ? ` — já vinculado a ${takenBy}` : ""}
                  </option>
                );
              })}
            </select>
          </label>
        ) : (
          <label>
            ID do usuário (`user_id`)
            <input
              type="text"
              required
              value={selectedUserId}
              onChange={(e) => setSelectedUserId(e.target.value)}
              placeholder="Cole o UUID da conta cadastrada em Usuários"
            />
          </label>
        )}

        {(localError || error) && (
          <div role="alert" className="alert alert-err">
            {localError ?? error}
          </div>
        )}

        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? "Vinculando..." : "Confirmar vínculo 1:1"}
          </button>
          <button type="button" className="btn-secondary" onClick={onCancel}>
            Cancelar
          </button>
        </div>
      </div>
    </form>
  );
}