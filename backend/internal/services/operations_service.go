package services

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

var (
	validPriorities     = []string{"low", "medium", "high", "critical"}
	validWorkforceModes = []string{"aggregate", "individual", "both"}
	validProjectStatus  = []string{"planned", "in_progress", "on_hold", "completed", "cancelled"}
	validWOStatus       = []string{"draft", "planned", "in_progress", "blocked", "completed", "cancelled"}
	validActivityStatus = []string{"pending", "in_progress", "blocked", "done", "cancelled"}
)

// OperationsService concentra regras de validação para clientes, projetos, OS e atividades.
type OperationsService struct {
	repo *repositories.Repository
}

func NewOperationsService(repo *repositories.Repository) *OperationsService {
	return &OperationsService{repo: repo}
}

func validateDateRange(start, end string) error {
	var startT, endT time.Time
	var err error
	if start != "" {
		if startT, err = time.Parse("2006-01-02", start); err != nil {
			return validationError("data inicial deve estar no formato YYYY-MM-DD")
		}
	}
	if end != "" {
		if endT, err = time.Parse("2006-01-02", end); err != nil {
			return validationError("data final deve estar no formato YYYY-MM-DD")
		}
	}
	if start != "" && end != "" && endT.Before(startT) {
		return validationError("data final não pode ser anterior à data inicial")
	}
	return nil
}

func normalizeViewMode(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	switch v {
	case "", "active", "history":
		return v, nil
	default:
		return "", validationError("parâmetro view permitido: active ou history")
	}
}

func (s *OperationsService) ListClients() ([]models.Client, error) { return s.repo.ListClients() }
func (s *OperationsService) ListTeams() ([]models.Team, error)     { return s.repo.ListTeams() }

// ListProjectsForActor retorna lista global à gerência e lista por trabalhador à operação.
func (s *OperationsService) ListProjectsForActor(userID, role string) ([]models.Project, error) {
	if hasGlobalOperationsScope(role) {
		return s.repo.ListProjects()
	}
	return s.repo.ListProjectsByUser(userID)
}

// ListWorkOrdersForActor retorna OS de acordo com o escopo operacional do usuário.
func (s *OperationsService) ListWorkOrdersForActor(userID, role string) ([]models.WorkOrder, error) {
	return s.ListWorkOrdersForActorWithView(userID, role, "")
}

// ListWorkOrdersForActorWithView aplica escopo do ator + filtro de visão (`active` ou `history`).
func (s *OperationsService) ListWorkOrdersForActorWithView(userID, role, viewRaw string) ([]models.WorkOrder, error) {
	view, err := normalizeViewMode(viewRaw)
	if err != nil {
		return nil, err
	}
	if hasGlobalOperationsScope(role) {
		return s.repo.ListWorkOrdersByView(view)
	}
	return s.repo.ListWorkOrdersByUserAndView(userID, view)
}

// ListActivitiesForActor retorna atividades de acordo com o escopo operacional do usuário.
func (s *OperationsService) ListActivitiesForActor(userID, role string) ([]models.Activity, error) {
	return s.ListActivitiesForActorWithView(userID, role, "")
}

// ListActivitiesForActorWithView aplica escopo do ator + filtro de visão (`active` ou `history`).
func (s *OperationsService) ListActivitiesForActorWithView(userID, role, viewRaw string) ([]models.Activity, error) {
	view, err := normalizeViewMode(viewRaw)
	if err != nil {
		return nil, err
	}
	if hasGlobalOperationsScope(role) {
		return s.repo.ListActivitiesByView(view)
	}
	return s.repo.ListActivitiesByUserAndView(userID, view)
}

// hasGlobalOperationsScope libera consultas globais para os papéis de gerência.
func hasGlobalOperationsScope(role string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	return role == "admin" || role == "gerente"
}

func (s *OperationsService) ListChecklistTemplates() ([]models.ChecklistTemplate, error) {
	return s.repo.ListChecklistTemplates()
}

func (s *OperationsService) CreateClient(actorID string, in models.CreateClientInput) (models.Client, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return models.Client{}, validationError("nome do cliente é obrigatório")
	}
	return s.repo.CreateClient(actorID, models.Client{ID: uuid.NewString(), Name: name})
}

func normalizeProjectInput(in models.ProjectInput) (models.Project, error) {
	p := models.Project{
		ClientID:             strings.TrimSpace(in.ClientID),
		Name:                 strings.TrimSpace(in.Name),
		Description:          strings.TrimSpace(in.Description),
		StartDate:            strings.TrimSpace(in.StartDate),
		EndDate:              strings.TrimSpace(in.EndDate),
		WorkforceControlMode: strings.ToLower(strings.TrimSpace(in.WorkforceControlMode)),
		Status:               strings.ToLower(strings.TrimSpace(in.Status)),
	}
	if p.WorkforceControlMode == "" {
		p.WorkforceControlMode = "both"
	}
	if p.Status == "" {
		p.Status = "planned"
	}
	if p.ClientID == "" {
		return p, validationError("cliente é obrigatório")
	}
	if p.Name == "" {
		return p, validationError("nome do projeto é obrigatório")
	}
	if !slices.Contains(validWorkforceModes, p.WorkforceControlMode) {
		return p, validationError("modo de efetivo inválido")
	}
	if !slices.Contains(validProjectStatus, p.Status) {
		return p, validationError("status do projeto inválido")
	}
	if err := validateDateRange(p.StartDate, p.EndDate); err != nil {
		return p, err
	}
	return p, nil
}

func (s *OperationsService) CreateProject(actorID string, in models.ProjectInput) (models.Project, error) {
	p, err := normalizeProjectInput(in)
	if err != nil {
		return p, err
	}
	p.ID = uuid.NewString()
	return s.repo.CreateProject(actorID, p)
}

func (s *OperationsService) UpdateProject(actorID, id string, in models.ProjectInput) (models.Project, error) {
	prev, err := s.repo.GetProjectByID(id)
	if err != nil {
		return models.Project{}, err
	}
	next, err := normalizeProjectInput(in)
	if err != nil {
		return next, err
	}
	next.ID = prev.ID
	return s.repo.UpdateProject(actorID, prev, next)
}

func (s *OperationsService) DeleteProject(actorID, id string) error {
	prev, err := s.repo.GetProjectByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteProject(actorID, prev)
}
