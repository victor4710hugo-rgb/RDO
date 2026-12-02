import { request } from "@/lib/api";
import { withOfflineCache } from "@/lib/sync-engine";
import type {
  Activity,
  ActivityInput,
  Client,
  Project,
  ProjectInput,
  WorkOrder,
  WorkOrderInput,
} from "@/types";

export const operationsService = {
  clients: () => withOfflineCache("clients", () => request<Client[]>("/clients")),
  createClient: (name: string) =>
    request<Client>("/clients", { method: "POST", body: { name } }),

  projects: () => withOfflineCache("projects", () => request<Project[]>("/projects")),
  createProject: (input: ProjectInput) =>
    request<Project>("/projects", { method: "POST", body: input }),
  updateProject: (id: string, input: ProjectInput) =>
    request<Project>(`/projects/${id}`, { method: "PUT", body: input }),
  deleteProject: (id: string) =>
    request<void>(`/projects/${id}`, { method: "DELETE" }),

  workOrders: () => withOfflineCache("work_orders", () => request<WorkOrder[]>("/work-orders")),
  createWorkOrder: (input: WorkOrderInput) =>
    request<WorkOrder>("/work-orders", { method: "POST", body: input }),
  updateWorkOrder: (id: string, input: WorkOrderInput) =>
    request<WorkOrder>(`/work-orders/${id}`, { method: "PUT", body: input }),
  deleteWorkOrder: (id: string) =>
    request<void>(`/work-orders/${id}`, { method: "DELETE" }),

  activities: () => withOfflineCache("activities", () => request<Activity[]>("/activities")),
  createActivity: (input: ActivityInput) =>
    request<Activity>("/activities", { method: "POST", body: input }),
  updateActivity: (id: string, input: ActivityInput) =>
    request<Activity>(`/activities/${id}`, { method: "PUT", body: input }),
  deleteActivity: (id: string) =>
    request<void>(`/activities/${id}`, { method: "DELETE" }),
};
