"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/components/auth/AuthProvider";
import { hasPermission, isManagement } from "@/lib/access";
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

interface NavItem {
  href: string;
  label: string;
  icon: typeof IconDashboard;
  visible: boolean;
}

export default function Sidebar({
  open = false,
  onNavigate,
}: {
  open?: boolean;
  onNavigate?: () => void;
}) {
  const pathname = usePathname();
  const { user } = useAuth();
  const manager = isManagement(user);
  const isFieldOnly = !manager && user?.visibility_scope === "activity";
  const isAdmin = user?.role.trim().toLowerCase() === "admin";

  const operationLinks: NavItem[] = [
    { href: "/", label: "Dashboard", icon: IconDashboard, visible: true },
    {
      href: "/projetos",
      label: "Projetos",
      icon: IconProjects,
      visible: hasPermission(user, "projects.read") && !isFieldOnly,
    },
    {
      href: "/ordens-servico",
      label: "Ordens de Serviço",
      icon: IconWorkOrders,
      visible: hasPermission(user, "work_orders.read") && !isFieldOnly,
    },
    {
      href: "/pessoas",
      label: "Pessoas e Equipes",
      icon: IconUsers,
      visible: hasPermission(user, "projects.read") && !isFieldOnly,
    },
    {
      href: "/atividades",
      label: "Atividades",
      icon: IconActivities,
      visible: hasPermission(user, "activities.read"),
    },
    {
      href: "/rdo",
      label: "Relatórios (RDO)",
      icon: IconRdo,
      visible: hasPermission(user, "rdo.read"),
    },
    {
      href: "/sincronizacao",
      label: "Sincronização",
      icon: IconSync,
      visible:
        hasPermission(user, "sync.pull") ||
        hasPermission(user, "sync.push") ||
        hasPermission(user, "rdo.read"),
    },
  ].filter((item) => item.visible);

  const adminLinks: NavItem[] = [
    {
      href: "/usuarios",
      label: "Usuários",
      icon: IconUsers,
      visible: hasPermission(user, "users.manage"),
    },
    {
      href: "/papeis",
      label: "Papéis e Permissões",
      icon: IconRoles,
      visible: isAdmin,
    },
  ].filter((item) => item.visible);

  function renderLink(link: NavItem) {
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

        {adminLinks.length > 0 && (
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
