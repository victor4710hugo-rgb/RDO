import { request } from "@/lib/api";
import type { CreateUserInput, UpdateUserInput, User } from "@/types";

export const usersService = {
  list: () => request<User[]>("/users"),
  create: (input: CreateUserInput) =>
    request<User>("/users", { method: "POST", body: input }),
  update: (id: string, input: UpdateUserInput) =>
    request<User>(`/users/${id}`, { method: "PUT", body: input }),
  remove: (id: string) => request<void>(`/users/${id}`, { method: "DELETE" }),
};
