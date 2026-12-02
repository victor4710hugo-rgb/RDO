import type { Priority } from "./os";

export type ActivityStatus =
  | "pending"
  | "in_progress"
  | "blocked"
  | "done"
  | "cancelled";

export interface Activity {
  id: string;
  work_order_id: string;
  title: string;
  description?: string;
  priority: Priority;
  status: ActivityStatus;
  planned_progress: number;
  actual_progress: number;
  planned_start_date?: string;
  planned_end_date?: string;
  created_at: string;
  updated_at: string;
}

export interface ActivityInput {
  work_order_id: string;
  title: string;
  description?: string;
  priority: Priority;
  status: ActivityStatus;
  planned_progress: number;
  actual_progress: number;
  planned_start_date?: string;
  planned_end_date?: string;
}
