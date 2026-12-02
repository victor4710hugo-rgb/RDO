export type FieldReportStatus =
  | "draft"
  | "submitted"
  | "approved"
  | "rejected"
  | "closed";

export type MachineCondition =
  | ""
  | "operational"
  | "partially_operational"
  | "blocked";

export type ChecklistAnswerValue =
  | "compliant"
  | "non_compliant"
  | "not_applicable"
  | "not_checked";

export type ReportActivityStatus =
  | "not_started"
  | "in_progress"
  | "blocked"
  | "completed";

export type OccurrenceSeverity = "low" | "medium" | "high" | "critical";

export type SyncStatus = "pending" | "syncing" | "synced" | "error" | "conflict";

export interface Team {
  id: string;
  name: string;
  team_type: string;
  description: string;
  status: string;
}

export interface ChecklistItem {
  id: string;
  template_id: string;
  description: string;
  sequence: number;
  is_critical: boolean;
  required: boolean;
}

export interface ChecklistTemplate {
  id: string;
  name: string;
  description: string;
  category: string;
  version: number;
  items: ChecklistItem[];
}

export interface FieldReportWorkOrder {
  id?: string;
  work_order_id: string;
  number?: string;
  title?: string;
  notes?: string;
}

export interface FieldReportTeam {
  id?: string;
  team_id: string;
  team_name?: string;
  workforce_mode: "aggregate" | "individual";
  workers_count?: number | null;
  shift_start?: string;
  shift_end?: string;
  hours_worked?: number | null;
  notes?: string;
}

export interface FieldReportActivity {
  id?: string;
  activity_id: string;
  activity_title?: string;
  team_id?: string | null;
  execution_sequence?: number;
  actual_progress?: number | null;
  hours_worked?: number | null;
  status: ReportActivityStatus;
  notes?: string;
  non_completion_reason?: string;
}

export interface FieldReportOccurrence {
  id?: string;
  work_order_id?: string | null;
  activity_id?: string | null;
  title: string;
  description: string;
  occurrence_type: string;
  severity: OccurrenceSeverity;
  status?: string;
  occurred_at?: string;
}

export interface FieldReportChecklistAnswer {
  checklist_item_id: string;
  description?: string;
  answer: ChecklistAnswerValue;
  notes?: string;
}

export interface FieldReportChecklist {
  id?: string;
  template_id: string;
  template_version?: number;
  status?: string;
  answers: FieldReportChecklistAnswer[];
}

export interface FieldReportPayload {
  weather?: string;
  workforce?: number;
  notes?: string;
  checklist?: { item: string; ok: boolean }[];
}

export interface FieldReport {
  id: string;
  project_id: string;
  report_number: string;
  report_date: string;
  area?: string;
  weather_condition?: string;
  weather_notes?: string;
  shift_start?: string;
  shift_end?: string;
  general_notes?: string;
  next_shift_instructions?: string;
  machine_condition?: MachineCondition;
  status: FieldReportStatus;
  version: number;
  payload?: string | null;
  created_by_user_id?: string | null;
  submitted_at?: string | null;
  approved_at?: string | null;
  work_orders?: FieldReportWorkOrder[];
  teams?: FieldReportTeam[];
  activities?: FieldReportActivity[];
  occurrences?: FieldReportOccurrence[];
  checklist?: FieldReportChecklist | null;
  created_at: string;
  updated_at: string;
}

export interface FieldReportInput {
  id: string;
  project_id: string;
  report_number: string;
  report_date: string;
  area?: string;
  weather_condition?: string;
  shift_start?: string;
  shift_end?: string;
  general_notes?: string;
  next_shift_instructions?: string;
  machine_condition?: MachineCondition;
  status?: FieldReportStatus;
  version: number;
  payload?: string;
  work_orders?: FieldReportWorkOrder[];
  teams?: FieldReportTeam[];
  activities?: FieldReportActivity[];
  occurrences?: FieldReportOccurrence[];
  checklist?: FieldReportChecklist | null;
}

export interface FieldReportStatusInput {
  status: FieldReportStatus;
  version: number;
  reason?: string;
}

export interface SyncRecord {
  id: string;
  entity_type: string;
  entity_id: string;
  device_id?: string | null;
  operation: "create" | "update" | "delete";
  status: SyncStatus;
  record_version: number;
  attempts: number;
  last_error?: string | null;
  synced_at?: string | null;
  created_at: string;
  updated_at: string;
}
