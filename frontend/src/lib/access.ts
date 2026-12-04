import type { User, VisibilityScope } from "@/types/auth";

export function isManagement(user: User | null | undefined): boolean {
  if (!user) return false;
  const role = user.role.trim().toLowerCase();
  return role === "admin" || role === "gerente";
}

export function hasPermission(
  user: User | null | undefined,
  permissionCode: string,
): boolean {
  if (!user) return false;
  if (user.role.trim().toLowerCase() === "admin") return true;
  return Boolean(user.permissions?.includes(permissionCode));
}

export function scopeLabel(scope?: VisibilityScope): string {
  switch (scope) {
    case "global":
      return "Visão 360°";
    case "leader":
      return "Liderança";
    case "activity":
      return "Campo";
    case "none":
      return "Sem vínculo";
    default:
      return "";
  }
}

export function formatIsoDate(value?: string | null): string {
  if (!value) return "—";
  const datePart = value.trim().slice(0, 10);
  const parts = datePart.split("-");
  if (parts.length !== 3) return value;
  const [year, month, day] = parts;
  if (year.length !== 4 || month.length !== 2 || day.length !== 2) return value;
  return `${day}/${month}/${year}`;
}
