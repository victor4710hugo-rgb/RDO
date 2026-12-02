"use client";

import type { User } from "@/types";

interface UsersTableProps {
  users: User[];
  currentUserId?: string;
  onEdit: (user: User) => void;
  onDelete: (user: User) => void;
}

export default function UsersTable({
  users,
  currentUserId,
  onEdit,
  onDelete,
}: UsersTableProps) {
  return (
    <div style={{ overflowX: "auto" }}>
      <table style={{ width: "100%", borderCollapse: "collapse" }}>
        <thead>
          <tr style={{ textAlign: "left", borderBottom: "1px solid var(--bd)" }}>
            <th style={{ padding: "0.65rem" }}>Nome</th>
            <th style={{ padding: "0.65rem" }}>E-mail</th>
            <th style={{ padding: "0.65rem" }}>Papel</th>
            <th style={{ padding: "0.65rem" }}>Status</th>
            <th style={{ padding: "0.65rem" }}>Ações</th>
          </tr>
        </thead>
        <tbody>
          {users.map((u) => {
            const isSelf = u.id === currentUserId;
            return (
              <tr key={u.id} style={{ borderBottom: "1px solid var(--bd)" }}>
                <td style={{ padding: "0.65rem" }}>
                  {u.name} {isSelf ? "(você)" : ""}
                </td>
                <td style={{ padding: "0.65rem" }}>{u.email}</td>
                <td style={{ padding: "0.65rem" }}>{u.role}</td>
                <td style={{ padding: "0.65rem" }}>{u.status}</td>
                <td style={{ padding: "0.65rem", display: "flex", gap: "0.5rem" }}>
                  <button type="button" className="btn-secondary" onClick={() => onEdit(u)}>
                    Editar
                  </button>
                  <button
                    type="button"
                    className="btn-danger"
                    disabled={isSelf}
                    onClick={() => onDelete(u)}
                  >
                    Excluir
                  </button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
