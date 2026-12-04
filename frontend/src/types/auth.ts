export type UserRole = string;

export type UserStatus = "active" | "inactive" | "blocked";

export type VisibilityScope = "global" | "leader" | "activity" | "none";

export interface User {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  permissions?: string[];
  status: UserStatus;
  worker_id?: string | null;
  order_number?: string;
  visibility_scope?: VisibilityScope;
  created_at: string;
  updated_at: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface CreateUserInput {
  name: string;
  email: string;
  password: string;
  role: UserRole;
}

export interface UpdateUserInput {
  name: string;
  email: string;
  role: UserRole;
  status?: UserStatus;
  password?: string;
}
