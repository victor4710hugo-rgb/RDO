package models

// CreateClientInput é o corpo de POST /api/v1/clients.
type CreateClientInput struct {
	Name string `json:"name"`
}

// ProjectInput é o corpo de POST /api/v1/projects e PUT /api/v1/projects/{id}.
type ProjectInput struct {
	ClientID             string `json:"client_id"`
	Name                 string `json:"name"`
	Description          string `json:"description,omitempty"`
	StartDate            string `json:"start_date,omitempty"`
	EndDate              string `json:"end_date,omitempty"`
	WorkforceControlMode string `json:"workforce_control_mode"`
	Status               string `json:"status"`
}

// WorkOrderInput é o corpo de POST /api/v1/work-orders e PUT /api/v1/work-orders/{id}.
type WorkOrderInput struct {
	ProjectID        string  `json:"project_id"`
	UnitID           *string `json:"unit_id,omitempty"`
	Number           string  `json:"number"`
	Title            string  `json:"title"`
	Description      string  `json:"description,omitempty"`
	Priority         string  `json:"priority"`
	Status           string  `json:"status"`
	PlannedStartDate string  `json:"planned_start_date,omitempty"`
	PlannedEndDate   string  `json:"planned_end_date,omitempty"`
}

// ActivityInput é o corpo de POST /api/v1/activities e PUT /api/v1/activities/{id}.
type ActivityInput struct {
	WorkOrderID      string  `json:"work_order_id"`
	Title            string  `json:"title"`
	Description      string  `json:"description,omitempty"`
	Priority         string  `json:"priority"`
	Status           string  `json:"status"`
	PlannedProgress  float64 `json:"planned_progress"`
	ActualProgress   float64 `json:"actual_progress"`
	PlannedStartDate string  `json:"planned_start_date,omitempty"`
	PlannedEndDate   string  `json:"planned_end_date,omitempty"`
}

// WorkerUserLinkInput é o corpo para vincular um trabalhador existente a uma conta.
type WorkerUserLinkInput struct {
	UserID string `json:"user_id"`
}
