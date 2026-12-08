export type AssignmentTargetType = "work_order" | "activity";

export type AssignmentRole = "executor" | "leader" | "co_leader" | "inspector";

export type OperationalView = "active" | "history";

export interface Assignment {
  id: string;
  target_type: AssignmentTargetType;
  target_id: string;
  worker_id?: string | null;
  order_number?: string;
  worker_name?: string;
  team_id?: string | null;
  team_name?: string;
  assignment_role: AssignmentRole;
  start_date?: string | null;
  end_date?: string | null;
  is_active: boolean;
  created_at: string;
}

export interface AssignmentInput {
  worker_id?: string | null;
  team_id?: string | null;
  assignment_role: AssignmentRole;
  start_date?: string;
  end_date?: string;
}

export interface ExtendAssignmentInput {
  end_date: string | null;
}
