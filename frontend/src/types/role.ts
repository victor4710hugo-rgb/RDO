export interface Permission {
  id: string;
  code: string;
  description: string;
}

export interface Role {
  id: string;
  name: string;
  description: string;
  permissions: string[];
  users_count: number;
  created_at: string;
}

export interface RoleInput {
  name: string;
  description: string;
  permissions: string[];
}
