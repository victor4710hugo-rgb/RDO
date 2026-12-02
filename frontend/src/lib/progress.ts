import type { Activity } from "@/types";

export function activityProgress(activity: Activity): number {
  if (activity.status === "done" && activity.actual_progress <= 0) {
    return 100;
  }
  return Math.max(0, Math.min(100, activity.actual_progress));
}

export function averageProgress(activities: Activity[]): number {
  if (activities.length === 0) return 0;
  const total = activities.reduce(
    (sum, item) => sum + activityProgress(item),
    0,
  );
  return Math.round(total / activities.length);
}
