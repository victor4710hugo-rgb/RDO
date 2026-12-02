"use client";

import { useMemo, useState, type FormEvent } from "react";
import type { Permission, Role, RoleInput } from "@/types";

const GROUP_LABELS: Record<string, string> = {
  projects: "Projetos",
  work_orders: "Ordens de Serviço",
  activities: "Atividades",
  rdo: "Relatórios Diários (RDO)",
  sync: "Sincronização Offline",
  users: "Usuários",
  roles: "Papéis e Permissões",
};

const MASTER_LOCKED = new Set(["users.manage", "roles.manage"]);

const inputStyle = {
  padding: "0.55rem 0.7rem",
  borderRadius: "8px",
  border: "1px solid var(--bd)",
  background: "var(--surf)",
  color: "inherit",
};

interface RoleFormProps {
  editingRole: Role | null;
  permissionsCatalog: Permission[];
  submitting: boolean;
  error: string | null;
  onSave: (input: RoleInput) => Promise<void>;
  onCancel: () => void;
}

export default function RoleForm({
  editingRole,
  permissionsCatalog,
  submitting,
  error,
  onSave,
  onCancel,
}: RoleFormProps) {
  const isEditing = editingRole !== null;
  const isMaster = editingRole?.name.toLowerCase() === "admin";

  const [name, setName] = useState(editingRole?.name ?? "");
  const [description, setDescription] = useState(editingRole?.description ?? "");
  const [selected, setSelected] = useState<string[]>(editingRole?.permissions ?? []);
  const [localError, setLocalError] = useState<string | null>(null);

  const grouped = useMemo(() => {
    const map = new Map<string, Permission[]>();
    for (const perm of permissionsCatalog) {
      const prefix = perm.code.split(".")[0] ?? "outros";
      const list = map.get(prefix) ?? [];
      list.push(perm);
      map.set(prefix, list);
    }
    return Array.from(map.entries());
  }, [permissionsCatalog]);

  function togglePermission(code: string) {
    if (isMaster && MASTER_LOCKED.has(code)) return;
    setSelected((prev) =>
      prev.includes(code) ? prev.filter((item) => item !== code) : [...prev, code],
    );
  }

  function selectAll() {
    setSelected(permissionsCatalog.map((p) => p.code));
  }

  function clearAll() {
    setSelected(isMaster ? Array.from(MASTER_LOCKED) : []);
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLocalError(null);
    if (name.trim().length < 2) {
      setLocalError("Informe um nome com pelo menos 2 caracteres.");
      return;
    }
    await onSave({
      name: name.trim().toLowerCase(),
      description: description.trim(),
      permissions: selected,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="glass" style={{ display: "grid", gap: "1rem", padding: "1.25rem" }}>
      <h2 style={{ margin: 0, fontSize: "1.1rem" }}>
        {isEditing ? `Editar papel: ${editingRole.name}` : "Novo papel"}
      </h2>

      <div style={{ display: "grid", gap: "0.85rem", gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))" }}>
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>Nome do papel</span>
          <input required disabled={isMaster} value={name} onChange={(e) => setName(e.target.value)} placeholder="ex.: encarregado" style={inputStyle} />
        </label>
        <label style={{ display: "grid", gap: "0.3rem" }}>
          <span>Descrição</span>
          <input value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Resumo das responsabilidades" style={inputStyle} />
        </label>
      </div>

      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", flexWrap: "wrap", gap: "0.5rem" }}>
        <strong>Permissões ({selected.length}/{permissionsCatalog.length})</strong>
        <div style={{ display: "flex", gap: "0.5rem" }}>
          <button type="button" className="chip" onClick={selectAll}>Marcar todas</button>
          <button type="button" className="chip" onClick={clearAll}>Limpar</button>
        </div>
      </div>

      <div style={{ display: "grid", gap: "0.85rem", gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))" }}>
        {grouped.map(([group, perms]) => (
          <fieldset key={group} style={{ border: "1px solid var(--bd)", borderRadius: 8, padding: "0.75rem", margin: 0 }}>
            <legend style={{ fontWeight: 600, padding: "0 0.35rem" }}>
              {GROUP_LABELS[group] ?? group}
            </legend>
            <div style={{ display: "grid", gap: "0.45rem" }}>
              {perms.map((perm) => {
                const locked = isMaster && MASTER_LOCKED.has(perm.code);
                return (
                  <label key={perm.code} style={{ display: "flex", alignItems: "flex-start", gap: "0.5rem", cursor: locked ? "not-allowed" : "pointer" }}>
                    <input
                      type="checkbox"
                      checked={selected.includes(perm.code)}
                      disabled={locked}
                      onChange={() => togglePermission(perm.code)}
                    />
                    <span>
                      <code style={{ fontSize: "0.85rem" }}>{perm.code}</code>
                      <small style={{ display: "block", opacity: 0.8 }}>{perm.description}</small>
                    </span>
                  </label>
                );
              })}
            </div>
          </fieldset>
        ))}
      </div>

      {isMaster && (
        <small style={{ opacity: 0.8 }}>
          Por segurança, o papel mestre admin não pode ser renomeado nem perder users.manage e roles.manage.
        </small>
      )}
      {(localError || error) && (
        <div role="alert" className="alert alert-err">
          {localError ?? error}
        </div>
      )}
      <div className="form-actions">
        <button type="submit" disabled={submitting} className="btn-primary">
          {submitting ? "Salvando..." : isEditing ? "Salvar alterações" : "Criar papel"}
        </button>
        <button type="button" onClick={onCancel} className="btn-secondary">Cancelar</button>
      </div>
    </form>
  );
}
