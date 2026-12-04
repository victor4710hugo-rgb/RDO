import { request } from "@/lib/api";
import type { HealthRatiosResponse } from "@/types/dashboard";

export const dashboardService = {
  healthRatios: () =>
    request<HealthRatiosResponse>("/dashboard/health-ratios"),
};
