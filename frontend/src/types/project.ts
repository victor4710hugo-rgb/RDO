export type WorkforceControlMode = "aggregate" | "individual" | "both";

export type ProjectStatus =
  | "planned"
  | "in_progress"
  | "on_hold"
  | "completed"
  | "cancelled";

export interface Client {
  id: string;
  name: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface Project {
  id: string;
  client_id: string;
  client_name?: string;
  name: string;
  description?: string;
  start_date?: string;
  end_date?: string;
  workforce_control_mode: WorkforceControlMode;
  status: ProjectStatus;
  created_at: string;
  updated_at: string;
}

export interface ProjectInput {
  client_id: string;
  name: string;
  description?: string;
  start_date?: string;
  end_date?: string;
  workforce_control_mode: WorkforceControlMode;
  status: ProjectStatus;
}
