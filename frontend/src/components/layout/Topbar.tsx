"use client";

import { useState } from "react";
import { usePathname } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { SyncStatusBadge } from "@/components/sync/SyncStatusBadge";
import { IconMoon, IconSun } from "@/components/ui/Icons";
import { scopeLabel } from "@/lib/access";
import { toggleTheme, type Theme } from "@/lib/theme";

const ROUTE_TITLES: Record<string, string> = {
  "/": "Dashboard",
  "/projetos": "Projetos",
  "/ordens-servico": "Ordens de Serviço",
  "/atividades": "Atividades",
  "/rdo": "Relatórios Diários (RDO)",
  "/sincronizacao": "Sincronização Offline",
  "/pessoas": "Pessoas e Equipes",
  "/usuarios": "Usuários",
  "/papeis": "Papéis e Permissões",
};

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "US";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

export default function Topbar({ onMenuToggle }: { onMenuToggle: () => void }) {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const [theme, setTheme] = useState<Theme | null>(null);
  const current = pathname.startsWith("/rdo/")
    ? "Detalhe do RDO"
    : (ROUTE_TITLES[pathname] ?? "Operações");
  const scopeText = scopeLabel(user?.visibility_scope);

  return (
    <header className="topbar">
      <button type="button" className="mb" onClick={onMenuToggle}>
        Menu
      </button>
      <span className="crumb">
        RDO Campo › <b>{current}</b>
      </span>
      <span className="sp" />
      <SyncStatusBadge />
      <button
        type="button"
        className="btn-secondary btn-sm"
        onClick={() => setTheme(toggleTheme())}
        aria-label="Alternar tema claro e escuro"
      >
        {theme === "dark" ? <IconSun /> : <IconMoon />}
        <span>{theme === "dark" ? "Claro" : theme === "light" ? "Escuro" : "Tema"}</span>
      </button>
      {user && (
        <>
          {user.order_number && (
            <span className="badge mono" title="Matrícula operacional vinculada">
              {user.order_number}
            </span>
          )}
          <span className="badge" title={user.email}>
            {user.name} · <span className="mono">{user.role}</span>
            {scopeText ? ` · ${scopeText}` : ""}
          </span>
          <span className="av" aria-label="Perfil">
            {initials(user.name)}
          </span>
          <button type="button" className="btn-ghost btn-sm" onClick={logout}>
            Sair
          </button>
        </>
      )}
    </header>
  );
}
