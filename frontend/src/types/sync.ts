import type {
  Activity,
  ChecklistTemplate,
  FieldReport,
  FieldReportInput,
  Project,
  Team,
  WorkOrder,
} from "./index";

export type OutboxStatus = "pending" | "syncing" | "error" | "conflict";

export interface OutboxEntry {
  id: string;
  operation: "create" | "update";
  status: OutboxStatus;
  payload: FieldReportInput;
  attempts: number;
  last_error?: string;
  conflict_id?: string;
  updated_at: string;
}

export interface SyncConflict {
  id: string;
  entity_type: string;
  entity_id: string;
  device_id?: string | null;
  server_version: number;
  client_version: number;
  client_payload: string;
  server_payload: string;
  status: "pending" | "resolved";
  resolution?: string | null;
  resolved_by_user_id?: string | null;
  resolved_at?: string | null;
  created_at: string;
}

export interface SyncPullResponse {
  server_time: string;
  projects: Project[];
  work_orders: WorkOrder[];
  activities: Activity[];
  teams: Team[];
  checklist_templates: ChecklistTemplate[];
  field_reports: FieldReport[];
  conflicts: SyncConflict[];
}

export interface SyncPushItemResult {
  entity_id: string;
  status: "synced" | "conflict" | "error";
  error?: string;
  conflict_id?: string;
  server_report?: FieldReport;
}

export interface SyncPushResponse {
  server_time: string;
  results: SyncPushItemResult[];
}
