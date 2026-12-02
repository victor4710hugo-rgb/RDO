import { request } from "@/lib/api";
import type {
  FieldReportInput,
  SyncConflict,
  SyncPullResponse,
  SyncPushResponse,
} from "@/types";

export const syncService = {
  pull: (since?: string) => {
    const query = since ? `?since=${encodeURIComponent(since)}` : "";
    return request<SyncPullResponse>(`/sync/pull${query}`);
  },
  push: (payload: {
    device_id: string;
    device_name?: string;
    platform?: "android" | "ios" | "desktop";
    app_version?: string;
    items: { operation: "create" | "update"; field_report: FieldReportInput }[];
  }) => request<SyncPushResponse>("/sync/push", { method: "POST", body: payload }),
  conflicts: () => request<SyncConflict[]>("/sync/conflicts"),
  resolveConflict: (id: string, resolution: "keep_server" | "apply_client") =>
    request<SyncConflict>(`/sync/conflicts/${id}/resolve`, {
      method: "POST",
      body: { resolution },
    }),
};
