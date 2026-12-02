"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import {
  IconActivities,
  IconDashboard,
  IconProjects,
  IconRdo,
  IconRoles,
  IconSync,
  IconUsers,
  IconWorkOrders,
} from "@/components/ui/Icons";

const operationLinks = [
  { href: "/", label: "Dashboard", icon: IconDashboard },
  { href: "/projetos", label: "Projetos", icon: IconProjects },
  { href: "/ordens-servico", label: "Ordens de Serviço", icon: IconWorkOrders },
  { href: "/atividades", label: "Atividades", icon: IconActivities },
  { href: "/rdo", label: "Relatórios (RDO)", icon: IconRdo },
  { href: "/sincronizacao", label: "Sincronização", icon: IconSync },
];

const adminLinks = [
  { href: "/usuarios", label: "Usuários", icon: IconUsers },
  { href: "/papeis", label: "Papéis e Permissões", icon: IconRoles },
];

export default function Sidebar({
  open = false,
  onNavigate,
}: {
  open?: boolean;
  onNavigate?: () => void;
}) {
  const pathname = usePathname();
  const { user } = useAuth();
  const isAdmin = user?.role === "admin";

  function renderLink(link: (typeof operationLinks)[number]) {
    const isActive =
      link.href === "/" ? pathname === "/" : pathname.startsWith(link.href);
    const Icon = link.icon;
    return (
      <Link
        className={`nav-link${isActive ? " active" : ""}`}
        href={link.href}
        key={link.href}
        onClick={onNavigate}
      >
        <Icon />
        <span>{link.label}</span>
      </Link>
    );
  }

  return (
    <aside className={`sidebar${open ? " open" : ""}`}>
      <div className="brand">
        <span className="brand-mark">RDO</span>
        <div>
          <b>Plataforma RDO</b>
          <small>Operações de Campo</small>
        </div>
      </div>

      <nav aria-label="Navegação principal">
        <div className="nav-group">
          <div className="nav-label">Operação</div>
          {operationLinks.map(renderLink)}
        </div>

        {isAdmin && (
          <div className="nav-group">
            <div className="nav-label">Administração</div>
            {adminLinks.map(renderLink)}
          </div>
        )}
      </nav>

      <div className="sidebar-foot">
        <span>RDO · Versão Alfa</span>
        <span className="mono" style={{ fontSize: 10.5, color: "var(--accent)" }}>v0.4</span>
      </div>
    </aside>
  );
}
