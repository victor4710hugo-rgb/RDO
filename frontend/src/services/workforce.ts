import { request } from "@/lib/api";
import type {
  Organization,
  OrganizationInput,
  TeamInput,
  TeamMember,
  TeamMemberInput,
  Worker,
  WorkerInput,
  WorkerUserLinkResponse,
  WorkforceTeam,
} from "@/types/workforce";

export const workforceService = {
  listOrganizations: () => request<Organization[]>("/organizations"),
  createOrganization: (input: OrganizationInput) =>
    request<Organization>("/organizations", { method: "POST", body: input }),
  updateOrganization: (id: string, input: OrganizationInput) =>
    request<Organization>(`/organizations/${id}`, { method: "PUT", body: input }),

  listWorkers: (params?: { worker_type?: string; status?: string }) => {
    const query = new URLSearchParams();
    if (params?.worker_type) query.set("worker_type", params.worker_type);
    if (params?.status) query.set("status", params.status);
    const suffix = query.toString() ? `?${query.toString()}` : "";
    return request<Worker[]>(`/workers${suffix}`);
  },
  createWorker: (input: WorkerInput) =>
    request<Worker>("/workers", { method: "POST", body: input }),
  updateWorker: (id: string, input: WorkerInput) =>
    request<Worker>(`/workers/${id}`, { method: "PUT", body: input }),
  deleteWorker: (id: string) =>
    request<void>(`/workers/${id}`, { method: "DELETE" }),
  linkWorkerUser: (workerId: string, userId: string) =>
    request<WorkerUserLinkResponse>(`/workers/${workerId}/user-link`, {
      method: "PATCH",
      body: { user_id: userId },
    }),

  listTeams: () => request<WorkforceTeam[]>("/teams"),
  createTeam: (input: TeamInput) =>
    request<WorkforceTeam>("/teams", { method: "POST", body: input }),
  updateTeam: (id: string, input: TeamInput) =>
    request<WorkforceTeam>(`/teams/${id}`, { method: "PUT", body: input }),
  deleteTeam: (id: string) =>
    request<void>(`/teams/${id}`, { method: "DELETE" }),
  listTeamMembers: (teamId: string) =>
    request<TeamMember[]>(`/teams/${teamId}/members`),
  addTeamMember: (teamId: string, input: TeamMemberInput) =>
    request<TeamMember>(`/teams/${teamId}/members`, {
      method: "POST",
      body: input,
    }),
  closeTeamMember: (teamId: string, memberId: string, endDate?: string) =>
    request<void>(`/teams/${teamId}/members/${memberId}/close`, {
      method: "PATCH",
      body: endDate ? { end_date: endDate } : {},
    }),
};
