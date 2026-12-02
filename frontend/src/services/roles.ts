import { request } from "@/lib/api";
import type { Permission, Role, RoleInput } from "@/types";

export const rolesService = {
  listPermissions: () => request<Permission[]>("/permissions"),
  list: () => request<Role[]>("/roles"),
  getById: (id: string) => request<Role>(`/roles/${id}`),
  create: (input: RoleInput) =>
    request<Role>("/roles", { method: "POST", body: input }),
  update: (id: string, input: RoleInput) =>
    request<Role>(`/roles/${id}`, { method: "PUT", body: input }),
  remove: (id: string) => request<void>(`/roles/${id}`, { method: "DELETE" }),
};
