import { request } from "@/lib/api";
import type {
  Assignment,
  AssignmentInput,
  AssignmentTargetType,
} from "@/types/assignment";

function basePath(targetType: AssignmentTargetType, targetId: string): string {
  return targetType === "work_order"
    ? `/work-orders/${targetId}/assignments`
    : `/activities/${targetId}/assignments`;
}

export const assignmentsService = {
  list: (targetType: AssignmentTargetType, targetId: string) =>
    request<Assignment[]>(basePath(targetType, targetId)),

  create: (
    targetType: AssignmentTargetType,
    targetId: string,
    input: AssignmentInput,
  ) =>
    request<Assignment>(basePath(targetType, targetId), {
      method: "POST",
      body: input,
    }),

  extend: (
    targetType: AssignmentTargetType,
    targetId: string,
    assignmentId: string,
    endDate: string | null,
  ) =>
    request<Assignment>(
      `${basePath(targetType, targetId)}/${assignmentId}/extend`,
      { method: "PATCH", body: { end_date: endDate } },
    ),

  close: (
    targetType: AssignmentTargetType,
    targetId: string,
    assignmentId: string,
    endDate?: string,
  ) =>
    request<void>(
      `${basePath(targetType, targetId)}/${assignmentId}/close`,
      { method: "PATCH", body: endDate ? { end_date: endDate } : {} },
    ),
};
