export type OrganizationType = "internal" | "contractor";
export type WorkerType = "internal" | "contractor" | "client";
export type CatalogStatus = "active" | "inactive";

export interface Organization {
  id: string;
  name: string;
  document?: string;
  organization_type: OrganizationType;
  email?: string;
  phone?: string;
  status: CatalogStatus;
  created_at: string;
  updated_at: string;
}

export interface OrganizationInput {
  name: string;
  document?: string;
  organization_type: OrganizationType;
  email?: string;
  phone?: string;
  status?: CatalogStatus;
}

export interface Worker {
  id: string;
  order_number: string;
  organization_id?: string | null;
  organization_name?: string;
  client_id?: string | null;
  client_name?: string;
  user_id?: string | null;
  linked_user_email?: string;
  linked_user_name?: string;
  name: string;
  document?: string;
  job_title?: string;
  worker_type: WorkerType;
  status: CatalogStatus;
  created_at: string;
  updated_at: string;
}

export interface WorkerInput {
  organization_id?: string | null;
  client_id?: string | null;
  name: string;
  document?: string;
  job_title?: string;
  worker_type: WorkerType;
  status?: CatalogStatus;
}

export interface WorkerUserLinkResponse {
  worker_id: string;
  user_id: string;
}

export interface WorkforceTeam {
  id: string;
  organization_id?: string | null;
  name: string;
  team_type: OrganizationType;
  description: string;
  status: CatalogStatus;
}

export interface TeamInput {
  organization_id?: string | null;
  name: string;
  team_type: OrganizationType;
  description?: string;
  status?: CatalogStatus;
}

export interface TeamMember {
  id: string;
  team_id: string;
  worker_id: string;
  order_number: string;
  worker_name: string;
  job_title?: string;
  member_role?: string;
  start_date: string;
  end_date?: string | null;
}

export interface TeamMemberInput {
  worker_id: string;
  member_role?: string;
  start_date?: string;
}
