package models

import "time"

// Team representa uma equipe operacional disponível para alocação no RDO.
type Team struct {
	ID             string  `json:"id"`
	OrganizationID *string `json:"organization_id,omitempty"`
	Name           string  `json:"name"`
	TeamType       string  `json:"team_type"`
	Description    string  `json:"description"`
	Status         string  `json:"status"`
}

// ChecklistItem representa um item de um template de checklist.
type ChecklistItem struct {
	ID          string `json:"id"`
	TemplateID  string `json:"template_id"`
	Description string `json:"description"`
	Sequence    int    `json:"sequence"`
	IsCritical  bool   `json:"is_critical"`
	Required    bool   `json:"required"`
}

// ChecklistTemplate representa um modelo versionado de checklist.
type ChecklistTemplate struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Category    string          `json:"category"`
	Version     int             `json:"version"`
	Items       []ChecklistItem `json:"items"`
}

// FieldReportWorkOrder vincula uma OS ao RDO (N:N).
type FieldReportWorkOrder struct {
	ID          string `json:"id,omitempty"`
	WorkOrderID string `json:"work_order_id"`
	Number      string `json:"number,omitempty"`
	Title       string `json:"title,omitempty"`
	Notes       string `json:"notes,omitempty"`
}

// FieldReportTeam registra uma equipe e seu efetivo no RDO.
type FieldReportTeam struct {
	ID            string   `json:"id,omitempty"`
	TeamID        string   `json:"team_id"`
	TeamName      string   `json:"team_name,omitempty"`
	WorkforceMode string   `json:"workforce_mode"`
	WorkersCount  *int     `json:"workers_count,omitempty"`
	ShiftStart    string   `json:"shift_start,omitempty"`
	ShiftEnd      string   `json:"shift_end,omitempty"`
	HoursWorked   *float64 `json:"hours_worked,omitempty"`
	Notes         string   `json:"notes,omitempty"`
}

// FieldReportActivity registra a execução e avanço de uma atividade no RDO.
type FieldReportActivity struct {
	ID                  string   `json:"id,omitempty"`
	ActivityID          string   `json:"activity_id"`
	ActivityTitle       string   `json:"activity_title,omitempty"`
	TeamID              *string  `json:"team_id,omitempty"`
	ExecutionSequence   int      `json:"execution_sequence,omitempty"`
	ActualProgress      *float64 `json:"actual_progress,omitempty"`
	HoursWorked         *float64 `json:"hours_worked,omitempty"`
	Status              string   `json:"status"`
	Notes               string   `json:"notes,omitempty"`
	NonCompletionReason string   `json:"non_completion_reason,omitempty"`
}

// FieldReportOccurrence registra uma ocorrência vinculada ao RDO.
type FieldReportOccurrence struct {
	ID             string  `json:"id,omitempty"`
	WorkOrderID    *string `json:"work_order_id,omitempty"`
	ActivityID     *string `json:"activity_id,omitempty"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	OccurrenceType string  `json:"occurrence_type"`
	Severity       string  `json:"severity"`
	Status         string  `json:"status,omitempty"`
	OccurredAt     string  `json:"occurred_at,omitempty"`
}

// FieldReportChecklistAnswer representa a resposta de um item de checklist no RDO.
type FieldReportChecklistAnswer struct {
	ChecklistItemID string `json:"checklist_item_id"`
	Description     string `json:"description,omitempty"`
	Answer          string `json:"answer"`
	Notes           string `json:"notes,omitempty"`
}

// FieldReportChecklist instancia um template de checklist respondido no RDO.
type FieldReportChecklist struct {
	ID              string                       `json:"id,omitempty"`
	TemplateID      string                       `json:"template_id"`
	TemplateVersion int                          `json:"template_version,omitempty"`
	Status          string                       `json:"status,omitempty"`
	Answers         []FieldReportChecklistAnswer `json:"answers"`
}

// FieldReport representa um Relatório Diário de Obra (RDO) completo com relações.
type FieldReport struct {
	ID                    string                  `json:"id"`
	ProjectID             string                  `json:"project_id"`
	ReportNumber          string                  `json:"report_number"`
	ReportDate            string                  `json:"report_date"`
	Area                  string                  `json:"area,omitempty"`
	WeatherCondition      string                  `json:"weather_condition,omitempty"`
	WeatherNotes          string                  `json:"weather_notes,omitempty"`
	ShiftStart            string                  `json:"shift_start,omitempty"`
	ShiftEnd              string                  `json:"shift_end,omitempty"`
	GeneralNotes          string                  `json:"general_notes,omitempty"`
	NextShiftInstructions string                  `json:"next_shift_instructions,omitempty"`
	MachineCondition      string                  `json:"machine_condition,omitempty"`
	Status                string                  `json:"status"`
	Version               int                     `json:"version"`
	Payload               *string                 `json:"payload,omitempty"`
	CreatedByUserID       *string                 `json:"created_by_user_id,omitempty"`
	SubmittedAt           *string                 `json:"submitted_at,omitempty"`
	ApprovedAt            *string                 `json:"approved_at,omitempty"`
	WorkOrders            []FieldReportWorkOrder  `json:"work_orders,omitempty"`
	Teams                 []FieldReportTeam       `json:"teams,omitempty"`
	Activities            []FieldReportActivity   `json:"activities,omitempty"`
	Occurrences           []FieldReportOccurrence `json:"occurrences,omitempty"`
	Checklist             *FieldReportChecklist   `json:"checklist,omitempty"`
	CreatedAt             time.Time               `json:"created_at"`
	UpdatedAt             time.Time               `json:"updated_at"`
}

// FieldReportStatusInput é o corpo de POST /api/v1/field-reports/{id}/status.
type FieldReportStatusInput struct {
	Status  string `json:"status"`
	Version int    `json:"version"`
	Reason  string `json:"reason,omitempty"`
}
