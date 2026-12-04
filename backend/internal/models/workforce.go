package models

import "time"

// Organization representa uma empresa executora própria ou terceirizada.
type Organization struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Document         string    `json:"document,omitempty"`
	OrganizationType string    `json:"organization_type"`
	Email            string    `json:"email,omitempty"`
	Phone            string    `json:"phone,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// OrganizationInput é o payload de criação e edição de empresas.
type OrganizationInput struct {
	Name             string `json:"name"`
	Document         string `json:"document,omitempty"`
	OrganizationType string `json:"organization_type"`
	Email            string `json:"email,omitempty"`
	Phone            string `json:"phone,omitempty"`
	Status           string `json:"status,omitempty"`
}

// Worker representa uma pessoa operacional, independentemente de possuir login.
type Worker struct {
	ID               string    `json:"id"`
	OrderNumber      string    `json:"order_number"`
	OrganizationID   *string   `json:"organization_id,omitempty"`
	OrganizationName string    `json:"organization_name,omitempty"`
	ClientID         *string   `json:"client_id,omitempty"`
	ClientName       string    `json:"client_name,omitempty"`
	UserID           *string   `json:"user_id,omitempty"`
	LinkedUserEmail  string    `json:"linked_user_email,omitempty"`
	LinkedUserName   string    `json:"linked_user_name,omitempty"`
	Name             string    `json:"name"`
	Document         string    `json:"document,omitempty"`
	JobTitle         string    `json:"job_title,omitempty"`
	WorkerType       string    `json:"worker_type"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// WorkerInput é o payload de criação e edição cadastral de pessoas.
type WorkerInput struct {
	OrganizationID *string `json:"organization_id,omitempty"`
	ClientID       *string `json:"client_id,omitempty"`
	Name           string  `json:"name"`
	Document       string  `json:"document,omitempty"`
	JobTitle       string  `json:"job_title,omitempty"`
	WorkerType     string  `json:"worker_type"`
	Status         string  `json:"status,omitempty"`
}

// TeamInput é o payload de criação e edição de equipes de campo.
type TeamInput struct {
	OrganizationID *string `json:"organization_id,omitempty"`
	Name           string  `json:"name"`
	TeamType       string  `json:"team_type"`
	Description    string  `json:"description,omitempty"`
	Status         string  `json:"status,omitempty"`
}

// TeamMember representa a composição ativa ou histórica de uma equipe.
type TeamMember struct {
	ID          string  `json:"id"`
	TeamID      string  `json:"team_id"`
	WorkerID    string  `json:"worker_id"`
	OrderNumber string  `json:"order_number"`
	WorkerName  string  `json:"worker_name"`
	JobTitle    string  `json:"job_title,omitempty"`
	MemberRole  string  `json:"member_role,omitempty"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

// TeamMemberInput vincula uma pessoa a uma equipe.
type TeamMemberInput struct {
	WorkerID   string `json:"worker_id"`
	MemberRole string `json:"member_role,omitempty"`
	StartDate  string `json:"start_date,omitempty"`
}

// CloseTeamMemberInput encerra um vínculo preservando seu histórico.
type CloseTeamMemberInput struct {
	EndDate string `json:"end_date,omitempty"`
}
