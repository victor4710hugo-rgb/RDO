"use client";

import { useState } from "react";
import { useAuth } from "@/components/auth/AuthProvider";
import RoleForm from "@/components/roles/RoleForm";
import RoleList from "@/components/roles/RoleList";
import { ApiError, useApi } from "@/lib/api";
import { rolesService } from "@/services/roles";
import type { Permission, Role, RoleInput } from "@/types";

export default function PapeisPage() {
  const { user: currentUser } = useAuth();
  const isAdmin = currentUser?.role === "admin";

  const roles = useApi<Role[]>(() =>
    isAdmin ? rolesService.list() : Promise.resolve([]),
  );
  const permissions = useApi<Permission[]>(() =>
    isAdmin ? rolesService.listPermissions() : Promise.resolve([]),
  );

  const [formOpen, setFormOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<Role | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  if (!isAdmin) {
    return (
      <section style={{ display: "grid", gap: "0.75rem" }}>
        <h1>Acesso restrito (403)</h1>
        <p>
          Seu perfil ({currentUser?.role}) não possui permissão para gerenciar
          papéis e permissões.
        </p>
      </section>
    );
  }

  function openForm(target: Role | null) {
    setEditingRole(target);
    setActionError(null);
    setFeedback(null);
    setFormOpen(true);
  }

  function closeForm() {
    setFormOpen(false);
    setEditingRole(null);
    setActionError(null);
  }

  async function handleSave(input: RoleInput) {
    setSubmitting(true);
    setActionError(null);
    try {
      if (editingRole) {
        await rolesService.update(editingRole.id, input);
        setFeedback(`Papel "${input.name}" atualizado com sucesso.`);
      } else {
        await rolesService.create(input);
        setFeedback(`Papel "${input.name}" criado com sucesso.`);
      }
      closeForm();
      roles.reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao salvar papel.",
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleDelete(target: Role) {
    if (!window.confirm(`Deseja realmente excluir o papel "${target.name}"?`)) {
      return;
    }
    setActionError(null);
    setFeedback(null);
    try {
      await rolesService.remove(target.id);
      setFeedback(`Papel "${target.name}" excluído com sucesso.`);
      roles.reload();
    } catch (err) {
      setActionError(
        err instanceof ApiError ? err.message : "Erro ao excluir papel.",
      );
    }
  }

  return (
    <section style={{ display: "grid", gap: "1.25rem" }}>
      <header className="ph">
        <div>
          <h1>Gerenciador de Papéis e Permissões</h1>
          <p>Configure permissões por módulo e controle de acesso em tempo real.</p>
        </div>
        {!formOpen && (
          <button type="button" className="btn-primary" onClick={() => openForm(null)}>
            + Novo papel
          </button>
        )}
      </header>

      {feedback && <div role="status" className="alert alert-ok">{feedback}</div>}
      {!formOpen && actionError && <div role="alert" className="alert alert-err">{actionError}</div>}

      {formOpen && (
        <RoleForm
          key={editingRole?.id ?? "new"}
          editingRole={editingRole}
          permissionsCatalog={permissions.data ?? []}
          submitting={submitting}
          error={actionError}
          onSave={handleSave}
          onCancel={closeForm}
        />
      )}

      {(roles.loading || permissions.loading) && <p>Carregando papéis...</p>}
      {(roles.error || permissions.error) && (
        <p role="alert">Erro ao carregar dados: {roles.error ?? permissions.error}</p>
      )}
      {!roles.loading && !roles.error && roles.data && (
        <RoleList
          roles={roles.data}
          permissionsCatalog={permissions.data ?? []}
          onEdit={(r) => openForm(r)}
          onDelete={(r) => void handleDelete(r)}
        />
      )}
    </section>
  );
}
