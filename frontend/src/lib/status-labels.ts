import type {
  ActivityStatus,
  FieldReportStatus,
  Priority,
  ProjectStatus,
  WorkforceControlMode,
  WorkOrderStatus,
} from "@/types";

export const PROJECT_STATUS_LABEL: Record<ProjectStatus, string> = {
  planned: "Planejado",
  in_progress: "Em andamento",
  on_hold: "Pausado",
  completed: "Concluído",
  cancelled: "Cancelado",
};

export const WORK_ORDER_STATUS_LABEL: Record<WorkOrderStatus, string> = {
  draft: "Rascunho",
  planned: "Planejada",
  in_progress: "Em andamento",
  blocked: "Bloqueada",
  completed: "Concluída",
  cancelled: "Cancelada",
};

export const ACTIVITY_STATUS_LABEL: Record<ActivityStatus, string> = {
  pending: "Pendente",
  in_progress: "Em andamento",
  blocked: "Bloqueada",
  done: "Concluída",
  cancelled: "Cancelada",
};

export const FIELD_REPORT_STATUS_LABEL: Record<FieldReportStatus, string> = {
  draft: "Rascunho",
  submitted: "Enviado",
  approved: "Aprovado",
  rejected: "Rejeitado",
  closed: "Fechado",
};

export const PRIORITY_LABEL: Record<Priority, string> = {
  low: "Baixa",
  medium: "Média",
  high: "Alta",
  critical: "Crítica",
};

export const WORKFORCE_MODE_LABEL: Record<WorkforceControlMode, string> = {
  aggregate: "Por equipe",
  individual: "Individual",
  both: "Misto",
};
