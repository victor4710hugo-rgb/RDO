"use client";

import { usePathname } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";

const ROUTE_TITLES: Record<string, string> = {
  "/": "Dashboard",
  "/projetos": "Projetos",
  "/ordens-servico": "Ordens de Serviço",
  "/atividades": "Atividades",
  "/rdo": "Relatórios Diários (RDO)",
  "/usuarios": "Usuários",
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
  const current = ROUTE_TITLES[pathname] ?? "Operações";

  function toggleTheme() {
    const root = document.documentElement;
    root.dataset.theme = root.dataset.theme === "dark" ? "light" : "dark";
  }

  return (
    <header className="topbar">
      <button type="button" className="mb" onClick={onMenuToggle}>
        Menu
      </button>
      <span className="crumb">
        Plataforma RDO › <b>{current}</b>
      </span>
      <span className="sp" />
      <button type="button" className="chip" onClick={toggleTheme}>
        Tema
      </button>
      {user && (
        <>
          <span className="chip" title={user.email}>
            {user.name} ({user.role})
          </span>
          <span className="av" aria-label="Perfil">
            {initials(user.name)}
          </span>
          <button type="button" className="chip" onClick={logout}>
            Sair
          </button>
        </>
      )}
    </header>
  );
}