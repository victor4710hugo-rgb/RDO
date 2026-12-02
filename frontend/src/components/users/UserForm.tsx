"use client";

import { useState, type FormEvent } from "react";
import type {
  CreateUserInput,
  UpdateUserInput,
  User,
  UserRole,
  UserStatus,
} from "@/types";

interface UserFormProps {
  editingUser: User | null;
  currentUserId: string;
  availableRoles: string[];
  submitting: boolean;
  error: string | null;
  onCreate: (input: CreateUserInput) => Promise<void>;
  onUpdate: (id: string, input: UpdateUserInput) => Promise<void>;
  onCancel: () => void;
}

const inputStyle = {
  padding: "0.55rem 0.7rem",
  borderRadius: "8px",
  border: "1px solid var(--bd)",
  background: "var(--surf)",
  color: "inherit",
};

export default function UserForm({
  editingUser,
  currentUserId,
  availableRoles,
  submitting,
  error,
  onCreate,
  onUpdate,
  onCancel,
}: UserFormProps) {
  const isEditing = editingUser !== null;
  const isSelf = editingUser?.id === currentUserId;
  const roleOptions = availableRoles.length > 0 ? availableRoles : ["gerente", "admin"];
  const [name, setName] = useState(editingUser?.name ?? "");
  const [email, setEmail] = useState(editingUser?.email ?? "");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<UserRole>(
    editingUser?.role ?? (roleOptions.includes("gerente") ? "gerente" : roleOptions[0]),
  );
  const [status, setStatus] = useState<UserStatus>(
    editingUser?.status ?? "active"
  );
  const [localError, setLocalError] = useState<string | null>(null);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLocalError(null);
    if (!name.trim() || !email.trim()) {
      setLocalError("Nome e e-mail são obrigatórios.");
      return;
    }
    if (!isEditing && password.length < 8) {
      setLocalError("A senha deve ter no mínimo 8 caracteres.");
      return;
    }
    if (isEditing && password.length > 0 && password.length < 8) {
      setLocalError("A nova senha deve ter no mínimo 8 caracteres.");
      return;
    }

    if (isEditing) {
      const payload: UpdateUserInput = {
        name: name.trim(),
        email: email.trim(),
        role,
        status,
      };
      if (password.length > 0) payload.password = password;
      await onUpdate(editingUser.id, payload);
      return;
    }

    await onCreate({ name: name.trim(), email: email.trim(), password, role });
  }

  return (
    <form
      onSubmit={handleSubmit}
      style={{
        display: "grid",
        gap: "0.9rem",
        padding: "1.25rem",
        borderRadius: "10px",
        border: "1px solid var(--bd)",
      }}
    >
      <h2 style={{ margin: 0, fontSize: "1.1rem" }}>
        {isEditing ? `Editar usuário: ${editingUser.name}` : "Novo usuário"}
      </h2>
      <div
        style={{
          display: "grid",
          gap: "0.85rem",
          gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
        }}
      >
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>Nome</span>
          <input required value={name} onChange={(e) => setName(e.target.value)} style={inputStyle} />
        </label>
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>E-mail</span>
          <input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} style={inputStyle} />
        </label>
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>{isEditing ? "Nova senha (opcional)" : "Senha (mín. 8)"}</span>
          <input
            type="password"
            required={!isEditing}
            minLength={isEditing ? undefined : 8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder={isEditing ? "Deixe vazio para manter" : "••••••••"}
            style={inputStyle}
          />
        </label>
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>Papel</span>
          <select
            value={role}
            disabled={isSelf}
            onChange={(e) => setRole(e.target.value as UserRole)}
            style={inputStyle}
          >
            {roleOptions.map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
        </label>
        {isEditing && (
          <label style={{ display: "grid", gap: "0.3rem" }}>
            <span>Status</span>
            <select
              value={status}
              disabled={isSelf}
              onChange={(e) => setStatus(e.target.value as UserStatus)}
              style={inputStyle}
            >
              <option value="active">Ativo</option>
              <option value="inactive">Inativo</option>
              <option value="blocked">Bloqueado</option>
            </select>
          </label>
        )}
      </div>
      {isSelf && (
        <small style={{ opacity: 0.8 }}>
          Por segurança, não é permitido alterar o próprio papel ou status.
        </small>
      )}
      {(localError || error) && (
        <div role="alert" className="alert alert-err">
          {localError ?? error}
        </div>
      )}
      <div className="form-actions">
        <button type="submit" disabled={submitting} className="btn-primary">
          {submitting
            ? "Salvando..."
            : isEditing
              ? "Salvar alterações"
              : "Criar usuário"}
        </button>
        <button type="button" onClick={onCancel} className="btn-secondary">
          Cancelar
        </button>
      </div>
    </form>
  );
}
