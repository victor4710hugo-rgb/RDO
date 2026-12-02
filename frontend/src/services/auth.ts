import { request } from "@/lib/api";
import type { LoginResponse, User } from "@/types";

export const authService = {
  login: (email: string, password: string) =>
    request<LoginResponse>("/auth/login", {
      method: "POST",
      body: { email, password },
      skipAuthRedirect: true,
    }),
  me: () => request<User>("/auth/me"),
};
