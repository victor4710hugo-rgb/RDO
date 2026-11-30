"use client";

import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import UserForm from "@/components/users/UserForm";
import { api, ApiError, useApi } from "@/lib/api";
import type { CreateUserInput, UpdateUserInput, User } from "@/types";

export default function UsuariosPage() {
  const { user: currentUser } = useAuth();
  const isAdmin = currentUser?.role === "admin";
  const { data: users, error, loading, reload } = useApi<User[]>(() =>
    isAdmin ? api.users() : Promise.resolve([])
  );
  const [formOpen, setFormOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<User | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  if (!isAdmin) {
    return (
      <section style={{ display: "grid", gap: "0.75rem" }}>
        <h1>Acesso restrito (403)</h1>
        <p>
          Seu perfil ({currentUser?.role}) não possui permissão para gerenciar
          usuários.
        </p>
      </section>
    );
  }

  function openCreate() {
    setEditingUser(null);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  function openEdit(target: User) {
    setEditingUser(target);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  function closeForm() {
    setFormOpen(false);
    setEditingUser(null);
    setActionError(null);
  }

  async function handleCreate(input: CreateUserInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      await api.createUser(input);
      setFeedback("Usuário criado com sucesso.");
      closeForm();
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao criar usuário."
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleUpdate(id: string, input: UpdateUserInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      await api.updateUser(id, input);
      setFeedback("Usuário atualizado com sucesso.");
      closeForm();
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao atualizar usuário."
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(target: User) {
    if (target.id === currentUser?.id) {
      setActionError("Não é permitido excluir a própria conta.");
      return;
    }
    const confirmed = window.confirm(
      `Deseja realmente excluir ${target.name} (${target.email})?`
    );
    if (!confirmed) return;

    setActionError(null);
    setFeedback(null);
    try {
      await api.deleteUser(target.id);
      setFeedback(`Usuário ${target.name} excluído com sucesso.`);
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao excluir usuário."
      );
    }
  }

  return (
    <section style={{ display: "grid", gap: "1.25rem" }}>
      <header
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          gap: "1rem",
          flexWrap: "wrap",
        }}
      >
        <h1 style={{ margin: 0 }}>Gestão de Usuários</h1>
        {!formOpen && (
          <button type="button" className="chip" onClick={openCreate}>
            + Novo usuário
          </button>
        )}
      </header>
      {feedback && (
        <div role="status" style={{ color: "#15803d", fontSize: "0.95rem" }}>
          {feedback}
        </div>
      )}
      {!formOpen && actionError && (
        <div role="alert" style={{ color: "#b91c1c", fontSize: "0.95rem" }}>
          {actionError}
        </div>
      )}
      {formOpen && currentUser && (
        <UserForm
          key={editingUser?.id ?? "new"}
          currentUserId={currentUser.id}
          editingUser={editingUser}
          error={actionError}
          onCancel={closeForm}
          onCreate={handleCreate}
          onUpdate={handleUpdate}
          submitting={submitting}
        />
      )}
      {loading && <p>Carregando usuários...</p>}
      {error && <p role="alert">Erro ao carregar usuários: {error}</p>}
      {!loading && !error && users && (
        <div style={{ overflowX: "auto" }}>
          <table style={{ width: "100%", borderCollapse: "collapse" }}>
            <thead>
              <tr style={{ textAlign: "left", borderBottom: "1px solid currentColor" }}>
                <th style={{ padding: "0.65rem" }}>Nome</th>
                <th style={{ padding: "0.65rem" }}>E-mail</th>
                <th style={{ padding: "0.65rem" }}>Papel</th>
                <th style={{ padding: "0.65rem" }}>Status</th>
                <th style={{ padding: "0.65rem" }}>Ações</th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => {
                const isSelf = u.id === currentUser?.id;
                return (
                  <tr
                    key={u.id}
                    style={{ borderBottom: "1px solid rgba(128,128,128,0.25)" }}
                  >
                    <td style={{ padding: "0.65rem" }}>
                      {u.name} {isSelf ? "(você)" : ""}
                    </td>
                    <td style={{ padding: "0.65rem" }}>{u.email}</td>
                    <td style={{ padding: "0.65rem" }}>{u.role}</td>
                    <td style={{ padding: "0.65rem" }}>{u.status}</td>
                    <td style={{ padding: "0.65rem", display: "flex", gap: "0.5rem" }}>
                      <button type="button" className="chip" onClick={() => openEdit(u)}>
                        Editar
                      </button>
                      <button
                        type="button"
                        className="chip"
                        disabled={isSelf}
                        onClick={() => void handleDelete(u)}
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
      )}
    </section>
  );
}
