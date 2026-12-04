package services

import (
	"slices"
	"strings"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

var validAssignmentRoles = []string{"executor", "leader", "co_leader", "inspector"}

// AssignmentService valida regras de alocação, coliderança com prazo opcional,
// prorrogação de vencimento e encerramento sem perda de histórico.
type AssignmentService struct {
	repo *repositories.Repository
}

// NewAssignmentService cria o serviço de alocações com o repositório injetado.
func NewAssignmentService(repo *repositories.Repository) *AssignmentService {
	return &AssignmentService{repo: repo}
}

func (s *AssignmentService) ListWorkOrderAssignments(workOrderID string) ([]models.Assignment, error) {
	id := strings.TrimSpace(workOrderID)
	if id == "" {
		return nil, validationError("id da OS é obrigatório")
	}
	return s.repo.ListWorkOrderAssignments(id)
}

func (s *AssignmentService) CreateWorkOrderAssignment(actorID, workOrderID string, in models.AssignmentInput) (models.Assignment, error) {
	id := strings.TrimSpace(workOrderID)
	if id == "" {
		return models.Assignment{}, validationError("id da OS é obrigatório")
	}
	normalized, err := normalizeAssignmentInput(in)
	if err != nil {
		return models.Assignment{}, err
	}
	return s.repo.CreateAssignment(actorID, "work_order", id, normalized)
}

func (s *AssignmentService) ExtendWorkOrderAssignment(actorID, workOrderID, assignmentID string, in models.ExtendAssignmentInput) (models.Assignment, error) {
	endPtr, err := normalizeOptionalEndDate(in.EndDate)
	if err != nil {
		return models.Assignment{}, err
	}
	return s.repo.ExtendAssignment(actorID, "work_order", strings.TrimSpace(workOrderID), strings.TrimSpace(assignmentID), endPtr)
}

func (s *AssignmentService) CloseWorkOrderAssignment(actorID, workOrderID, assignmentID string, in models.CloseAssignmentInput) error {
	endDate, err := normalizeCloseDate(in.EndDate)
	if err != nil {
		return err
	}
	return s.repo.CloseAssignment(actorID, "work_order", strings.TrimSpace(workOrderID), strings.TrimSpace(assignmentID), endDate)
}

func (s *AssignmentService) ListActivityAssignments(activityID string) ([]models.Assignment, error) {
	id := strings.TrimSpace(activityID)
	if id == "" {
		return nil, validationError("id da atividade é obrigatório")
	}
	return s.repo.ListActivityAssignments(id)
}

func (s *AssignmentService) CreateActivityAssignment(actorID, activityID string, in models.AssignmentInput) (models.Assignment, error) {
	id := strings.TrimSpace(activityID)
	if id == "" {
		return models.Assignment{}, validationError("id da atividade é obrigatório")
	}
	normalized, err := normalizeAssignmentInput(in)
	if err != nil {
		return models.Assignment{}, err
	}
	return s.repo.CreateAssignment(actorID, "activity", id, normalized)
}

func (s *AssignmentService) ExtendActivityAssignment(actorID, activityID, assignmentID string, in models.ExtendAssignmentInput) (models.Assignment, error) {
	endPtr, err := normalizeOptionalEndDate(in.EndDate)
	if err != nil {
		return models.Assignment{}, err
	}
	return s.repo.ExtendAssignment(actorID, "activity", strings.TrimSpace(activityID), strings.TrimSpace(assignmentID), endPtr)
}

func (s *AssignmentService) CloseActivityAssignment(actorID, activityID, assignmentID string, in models.CloseAssignmentInput) error {
	endDate, err := normalizeCloseDate(in.EndDate)
	if err != nil {
		return err
	}
	return s.repo.CloseAssignment(actorID, "activity", strings.TrimSpace(activityID), strings.TrimSpace(assignmentID), endDate)
}

func normalizeAssignmentInput(in models.AssignmentInput) (models.AssignmentInput, error) {
	role := strings.ToLower(strings.TrimSpace(in.AssignmentRole))
	if role == "" {
		role = "executor"
	}
	if !slices.Contains(validAssignmentRoles, role) {
		return in, validationError("papel de alocação inválido (use executor, leader, co_leader ou inspector)")
	}

	var workerPtr, teamPtr *string
	if in.WorkerID != nil && strings.TrimSpace(*in.WorkerID) != "" {
		v := strings.TrimSpace(*in.WorkerID)
		workerPtr = &v
	}
	if in.TeamID != nil && strings.TrimSpace(*in.TeamID) != "" {
		v := strings.TrimSpace(*in.TeamID)
		teamPtr = &v
	}
	if (workerPtr == nil && teamPtr == nil) || (workerPtr != nil && teamPtr != nil) {
		return in, validationError("informe exatamente worker_id ou team_id para a alocação")
	}

	startDate := strings.TrimSpace(in.StartDate)
	if startDate == "" {
		startDate = time.Now().UTC().Format("2006-01-02")
	} else {
		parsedStart, err := time.Parse("02/01/2006", startDate)
		if err != nil {
			return in, validationError("start_date deve estar no formato DD/MM/AAAA")
		}
		startDate = parsedStart.Format("2006-01-02")
	}
	endDate := strings.TrimSpace(in.EndDate)
	if endDate != "" {
		parsedEnd, err := time.Parse("02/01/2006", endDate)
		if err != nil {
			return in, validationError("end_date deve estar no formato DD/MM/AAAA")
		}
		endDate = parsedEnd.Format("2006-01-02")
	}
	if err := validateDateRange(startDate, endDate); err != nil {
		return in, err
	}

	return models.AssignmentInput{
		WorkerID:       workerPtr,
		TeamID:         teamPtr,
		AssignmentRole: role,
		StartDate:      startDate,
		EndDate:        endDate,
	}, nil
}

func normalizeOptionalEndDate(endDate *string) (*string, error) {
	if endDate == nil || strings.TrimSpace(*endDate) == "" {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*endDate)
	parsed, err := time.Parse("02/01/2006", trimmed)
	if err != nil {
		return nil, validationError("end_date deve estar no formato DD/MM/AAAA")
	}
	normalized := parsed.Format("2006-01-02")
	return &normalized, nil
}

func normalizeCloseDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Now().UTC().Format("2006-01-02"), nil
	}
	parsed, err := time.Parse("02/01/2006", trimmed)
	if err != nil {
		return "", validationError("end_date deve estar no formato DD/MM/AAAA")
	}
	return parsed.Format("2006-01-02"), nil
}
