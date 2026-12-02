"use client";

import type { Permission, Role } from "@/types";

interface RoleListProps {
  roles: Role[];
  permissionsCatalog: Permission[];
  onEdit: (role: Role) => void;
  onDelete: (role: Role) => void;
}

export default function RoleList({
  roles,
  permissionsCatalog,
  onEdit,
  onDelete,
}: RoleListProps) {
  const permDesc = new Map(permissionsCatalog.map((p) => [p.code, p.description]));

  return (
    <div style={{ display: "grid", gap: "0.9rem" }}>
      {roles.map((role) => {
        const isMaster = role.name.toLowerCase() === "admin";
        const deleteBlocked = isMaster || role.users_count > 0;
        const deleteHint = isMaster
          ? "O papel mestre admin não pode ser excluído."
          : role.users_count > 0
            ? "Reatribua os usuários vinculados antes de excluir."
            : "Excluir papel";

        return (
          <article key={role.id} className="glass" style={{ padding: "1rem", display: "grid", gap: "0.75rem" }}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", gap: "0.75rem", flexWrap: "wrap" }}>
              <div>
                <h2 style={{ margin: 0, fontSize: "1.05rem" }}>
                  {role.name} {isMaster ? "(mestre)" : ""}
                </h2>
                <p style={{ margin: "0.25rem 0 0", opacity: 0.8, fontSize: "0.9rem" }}>
                  {role.description || "Sem descrição"} · {role.users_count}{" "}
                  {role.users_count === 1 ? "usuário ativo" : "usuários ativos"} ·{" "}
                  {role.permissions.length} permissões
                </p>
              </div>
              <div className="form-actions">
                <button type="button" className="btn-secondary" onClick={() => onEdit(role)}>
                  Editar
                </button>
                <button
                  type="button"
                  className="btn-danger"
                  disabled={deleteBlocked}
                  title={deleteHint}
                  onClick={() => onDelete(role)}
                >
                  Excluir
                </button>
              </div>
            </div>

            <div style={{ display: "flex", flexWrap: "wrap", gap: "0.4rem" }}>
              {role.permissions.length === 0 ? (
                <small style={{ opacity: 0.7 }}>Nenhuma permissão atribuída.</small>
              ) : (
                role.permissions.map((code) => (
                  <span key={code} className="badge" title={permDesc.get(code) ?? code}>
                    {code}
                  </span>
                ))
              )}
            </div>
          </article>
        );
      })}
    </div>
  );
}
