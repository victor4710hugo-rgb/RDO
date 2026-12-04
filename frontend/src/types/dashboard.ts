export interface EntityHealthRatio {
  on_schedule_pct: number;
  delayed_pct: number;
  blocked_pct?: number;
}

export interface MyScopeSummary {
  active_count: number;
  delayed_count: number;
  completed_history_count: number;
}

export interface HealthRatiosResponse {
  projects: EntityHealthRatio;
  work_orders: EntityHealthRatio;
  activities: EntityHealthRatio;
  my_scope: MyScopeSummary;
}
