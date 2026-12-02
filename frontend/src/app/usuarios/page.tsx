"use client";

import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import UserForm from "@/components/users/UserForm";
import UsersTable from "@/components/users/UsersTable";
import { ApiError, useApi } from "@/lib/api";
import { rolesService } from "@/services/roles";
import { usersService } from "@/services/users";
import type { CreateUserInput, Role, UpdateUserInput, User } from "@/types";

export default function UsuariosPage() {
  const { user: currentUser } = useAuth();
  const isAdmin = currentUser?.role === "admin";
  const { data: users, error, loading, reload } = useApi<User[]>(() =>
    isAdmin ? usersService.list() : Promise.resolve([]),
  );
  const { data: roles } = useApi<Role[]>(() =>
    isAdmin ? rolesService.list() : Promise.resolve([]),
  );
  const availableRoles = (roles ?? []).map((r) => r.name);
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

  function openForm(target: User | null) {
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
      await usersService.create(input);
      setFeedback("Usuário criado com sucesso.");
      closeForm();
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao criar usuário.",
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleUpdate(id: string, input: UpdateUserInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      await usersService.update(id, input);
      setFeedback("Usuário atualizado com sucesso.");
      closeForm();
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao atualizar usuário.",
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
    if (!window.confirm(`Deseja realmente excluir ${target.name} (${target.email})?`)) {
      return;
    }
    setActionError(null);
    setFeedback(null);
    try {
      await usersService.remove(target.id);
      setFeedback(`Usuário ${target.name} excluído com sucesso.`);
      reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao excluir usuário.",
      );
    }
  }

  return (
    <section style={{ display: "grid", gap: "1.25rem" }}>
      <header className="ph">
        <div>
          <h1>Gestão de Usuários</h1>
          <p>Administre contas, status e atribuição de papéis.</p>
        </div>
        {!formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Novo usuário
          </button>
        )}
      </header>
      {feedback && <div role="status" className="alert alert-ok">{feedback}</div>}
      {!formOpen && actionError && <div role="alert" className="alert alert-err">{actionError}</div>}
      {formOpen && currentUser && (
        <UserForm
          key={editingUser?.id ?? "new"}
          currentUserId={currentUser.id}
          availableRoles={availableRoles}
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
        <UsersTable
          users={users}
          currentUserId={currentUser?.id}
          onEdit={(u) => openForm(u)}
          onDelete={(u) => void handleDelete(u)}
        />
      )}
    </section>
  );
}
