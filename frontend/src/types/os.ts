export type Priority = "low" | "medium" | "high" | "critical";

export type WorkOrderStatus =
  | "draft"
  | "planned"
  | "in_progress"
  | "blocked"
  | "completed"
  | "cancelled";

export interface WorkOrder {
  id: string;
  project_id: string;
  unit_id?: string | null;
  number: string;
  title: string;
  description?: string;
  priority: Priority;
  status: WorkOrderStatus;
  planned_start_date?: string;
  planned_end_date?: string;
  created_at: string;
  updated_at: string;
}

export interface WorkOrderInput {
  project_id: string;
  unit_id?: string | null;
  number: string;
  title: string;
  description?: string;
  priority: Priority;
  status: WorkOrderStatus;
  planned_start_date?: string;
  planned_end_date?: string;
}
