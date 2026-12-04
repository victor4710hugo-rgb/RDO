package models

// EntityHealthRatio contém proporções relativas de uma entidade, de 0 a 100%.
type EntityHealthRatio struct {
	OnSchedulePct float64 `json:"on_schedule_pct"`
	DelayedPct    float64 `json:"delayed_pct"`
	BlockedPct    float64 `json:"blocked_pct,omitempty"`
}

// MyScopeSummary resume contadores operacionais do usuário autenticado.
type MyScopeSummary struct {
	ActiveCount           int `json:"active_count"`
	DelayedCount          int `json:"delayed_count"`
	CompletedHistoryCount int `json:"completed_history_count"`
}

// HealthRatiosResponse é o payload de GET /api/v1/dashboard/health-ratios.
type HealthRatiosResponse struct {
	Projects   EntityHealthRatio `json:"projects"`
	WorkOrders EntityHealthRatio `json:"work_orders"`
	Activities EntityHealthRatio `json:"activities"`
	MyScope    MyScopeSummary    `json:"my_scope"`
}
