import { request } from "@/lib/api";
import { withOfflineCache } from "@/lib/sync-engine";
import type {
  ChecklistTemplate,
  FieldReport,
  FieldReportInput,
  FieldReportStatusInput,
  Team,
} from "@/types";

export const rdoService = {
  list: () => withOfflineCache("field_reports", () => request<FieldReport[]>("/field-reports")),
  getById: (id: string) => request<FieldReport>(`/field-reports/${id}`),
  save: (report: FieldReportInput) =>
    request<FieldReport>("/field-reports", { method: "POST", body: report }),
  transitionStatus: (id: string, input: FieldReportStatusInput) =>
    request<FieldReport>(`/field-reports/${id}/status`, {
      method: "POST",
      body: input,
    }),
  teams: () => withOfflineCache("teams", () => request<Team[]>("/teams")),
  checklistTemplates: () =>
    withOfflineCache("checklist_templates", () =>
      request<ChecklistTemplate[]>("/checklist-templates"),
    ),
};
