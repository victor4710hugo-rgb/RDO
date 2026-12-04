"use client";

import { useState, type FormEvent } from "react";
import type { User } from "@/types";
import type { Worker } from "@/types/workforce";

interface Props {
  worker: Worker;
  workers: Worker[];
  users: User[] | null;
  canListUsers: boolean;
  submitting: boolean;
  error: string | null;
  onConfirm: (workerId: string, userId: string) => Promise<void>;
  onCancel: () => void;
}

export function WorkerLinkPanel({
  worker,
  workers,
  users,
  canListUsers,
  submitting,
  error,
  onConfirm,
  onCancel,
}: Props) {
  const [selectedUserId, setSelectedUserId] = useState(worker.user_id ?? "");
  const [localError, setLocalError] = useState<string | null>(null);
  const linkedByUser = new Map<string, string>();
  workers.forEach((item) => {
    if (item.user_id && item.id !== worker.id) linkedByUser.set(item.user_id, item.order_number);
  });

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const userId = selectedUserId.trim();
    setLocalError(userId ? null : "Selecione ou informe o usuário para vincular.");
    if (userId) await onConfirm(worker.id, userId);
  }

  return (
    <form onSubmit={handleSubmit} className="card" style={{ marginBottom: 16 }}>
      <h3 className="card-head">
        Vincular conta · <span className="mono">{worker.order_number}</span>
        <span>{worker.name}</span>
      </h3>
      <div className="pad" style={{ display: "grid", gap: 12 }}>
        <p style={{ margin: 0, color: "var(--mu)", fontSize: 13 }}>
          Cada conta de login só pode ser vinculada a uma pessoa. O vínculo controla o escopo operacional.
        </p>
        {canListUsers && users ? (
          <label>Usuário do sistema
            <select value={selectedUserId} onChange={(e) => setSelectedUserId(e.target.value)} required>
              <option value="">Selecione uma conta...</option>
              {users.map((item) => {
                const takenBy = linkedByUser.get(item.id);
                return (
                  <option key={item.id} value={item.id} disabled={Boolean(takenBy)}>
                    {item.name} ({item.email}) · {item.role}{takenBy ? ` — já vinculado a ${takenBy}` : ""}
                  </option>
                );
              })}
            </select>
          </label>
        ) : (
          <label>ID do usuário (`user_id`)
            <input type="text" required value={selectedUserId} onChange={(e) => setSelectedUserId(e.target.value)} />
          </label>
        )}
        {(localError || error) && <div role="alert" className="alert alert-err">{localError ?? error}</div>}
        <div className="form-actions">
          <button type="submit" className="btn-primary" disabled={submitting}>
            {submitting ? "Vinculando..." : "Confirmar vínculo 1:1"}
          </button>
          <button type="button" className="btn-secondary" onClick={onCancel}>Cancelar</button>
        </div>
      </div>
    </form>
  );
}
