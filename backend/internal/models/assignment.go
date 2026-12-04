package models

import "time"

// Assignment representa uma alocação operacional (pessoa PES-XXXX ou equipe)
// vinculada a uma Ordem de Serviço ou a uma Atividade.
type Assignment struct {
	ID             string    `json:"id"`
	TargetType     string    `json:"target_type"` // work_order | activity
	TargetID       string    `json:"target_id"`
	WorkerID       *string   `json:"worker_id,omitempty"`
	OrderNumber    string    `json:"order_number,omitempty"`
	WorkerName     string    `json:"worker_name,omitempty"`
	TeamID         *string   `json:"team_id,omitempty"`
	TeamName       string    `json:"team_name,omitempty"`
	AssignmentRole string    `json:"assignment_role"` // executor | leader | co_leader | inspector
	StartDate      *string   `json:"start_date,omitempty"`
	EndDate        *string   `json:"end_date,omitempty"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

// AssignmentInput é o payload para criar uma alocação em OS ou Atividade.
// Exige exatamente um alvo (`worker_id` ou `team_id`); `end_date` é opcional
// (quando nulo, a alocação/coliderança permanece ativa até a conclusão da frente).
type AssignmentInput struct {
	WorkerID       *string `json:"worker_id,omitempty"`
	TeamID         *string `json:"team_id,omitempty"`
	AssignmentRole string  `json:"assignment_role"`
	StartDate      string  `json:"start_date,omitempty"`
	EndDate        string  `json:"end_date,omitempty"`
}

// ExtendAssignmentInput permite prorrogar ou tornar contínuo (`end_date = null`)
// o prazo de um colíder ou executor sem duplicar o registro histórico.
type ExtendAssignmentInput struct {
	EndDate *string `json:"end_date"`
}

// CloseAssignmentInput encerra uma alocação preenchendo `end_date` (nunca exclui o histórico).
type CloseAssignmentInput struct {
	EndDate string `json:"end_date,omitempty"`
}

// OperationalContext resume o vínculo operacional do usuário autenticado para /auth/me.
type OperationalContext struct {
	WorkerID        *string
	OrderNumber     string
	VisibilityScope string // global | leader | activity | none
}
