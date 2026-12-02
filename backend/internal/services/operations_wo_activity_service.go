package services

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func normalizeWorkOrderInput(in models.WorkOrderInput) (models.WorkOrder, error) {
	o := models.WorkOrder{
		ProjectID:        strings.TrimSpace(in.ProjectID),
		UnitID:           in.UnitID,
		Number:           strings.TrimSpace(in.Number),
		Title:            strings.TrimSpace(in.Title),
		Description:      strings.TrimSpace(in.Description),
		Priority:         strings.ToLower(strings.TrimSpace(in.Priority)),
		Status:           strings.ToLower(strings.TrimSpace(in.Status)),
		PlannedStartDate: strings.TrimSpace(in.PlannedStartDate),
		PlannedEndDate:   strings.TrimSpace(in.PlannedEndDate),
	}
	if o.Priority == "" {
		o.Priority = "medium"
	}
	if o.Status == "" {
		o.Status = "planned"
	}
	if o.ProjectID == "" {
		return o, validationError("projeto é obrigatório")
	}
	if o.Number == "" || o.Title == "" {
		return o, validationError("número e título da OS são obrigatórios")
	}
	if !slices.Contains(validPriorities, o.Priority) {
		return o, validationError("prioridade da OS inválida")
	}
	if !slices.Contains(validWOStatus, o.Status) {
		return o, validationError("status da OS inválido")
	}
	if err := validateDateRange(o.PlannedStartDate, o.PlannedEndDate); err != nil {
		return o, err
	}
	return o, nil
}

func (s *OperationsService) CreateWorkOrder(actorID string, in models.WorkOrderInput) (models.WorkOrder, error) {
	o, err := normalizeWorkOrderInput(in)
	if err != nil {
		return o, err
	}
	o.ID = uuid.NewString()
	return s.repo.CreateWorkOrder(actorID, o)
}

func (s *OperationsService) UpdateWorkOrder(actorID, id string, in models.WorkOrderInput) (models.WorkOrder, error) {
	prev, err := s.repo.GetWorkOrderByID(id)
	if err != nil {
		return models.WorkOrder{}, err
	}
	next, err := normalizeWorkOrderInput(in)
	if err != nil {
		return next, err
	}
	next.ID = prev.ID
	return s.repo.UpdateWorkOrder(actorID, prev, next)
}

func (s *OperationsService) DeleteWorkOrder(actorID, id string) error {
	prev, err := s.repo.GetWorkOrderByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteWorkOrder(actorID, prev)
}

func normalizeActivityInput(in models.ActivityInput) (models.Activity, error) {
	a := models.Activity{
		WorkOrderID:      strings.TrimSpace(in.WorkOrderID),
		Title:            strings.TrimSpace(in.Title),
		Description:      strings.TrimSpace(in.Description),
		Priority:         strings.ToLower(strings.TrimSpace(in.Priority)),
		Status:           strings.ToLower(strings.TrimSpace(in.Status)),
		PlannedProgress:  in.PlannedProgress,
		ActualProgress:   in.ActualProgress,
		PlannedStartDate: strings.TrimSpace(in.PlannedStartDate),
		PlannedEndDate:   strings.TrimSpace(in.PlannedEndDate),
	}
	if a.Priority == "" {
		a.Priority = "medium"
	}
	if a.Status == "" {
		a.Status = "pending"
	}
	if a.WorkOrderID == "" || a.Title == "" {
		return a, validationError("OS e título da atividade são obrigatórios")
	}
	if !slices.Contains(validPriorities, a.Priority) {
		return a, validationError("prioridade da atividade inválida")
	}
	if !slices.Contains(validActivityStatus, a.Status) {
		return a, validationError("status da atividade inválido")
	}
	if a.PlannedProgress < 0 || a.PlannedProgress > 100 || a.ActualProgress < 0 || a.ActualProgress > 100 {
		return a, validationError("avanços planejado e real devem estar entre 0 e 100")
	}
	if err := validateDateRange(a.PlannedStartDate, a.PlannedEndDate); err != nil {
		return a, err
	}
	return a, nil
}

func (s *OperationsService) CreateActivity(actorID string, in models.ActivityInput) (models.Activity, error) {
	a, err := normalizeActivityInput(in)
	if err != nil {
		return a, err
	}
	a.ID = uuid.NewString()
	return s.repo.CreateActivity(actorID, a)
}

func (s *OperationsService) UpdateActivity(actorID, id string, in models.ActivityInput) (models.Activity, error) {
	prev, err := s.repo.GetActivityByID(id)
	if err != nil {
		return models.Activity{}, err
	}
	next, err := normalizeActivityInput(in)
	if err != nil {
		return next, err
	}
	next.ID = prev.ID
	return s.repo.UpdateActivity(actorID, prev, next)
}

func (s *OperationsService) DeleteActivity(actorID, id string) error {
	prev, err := s.repo.GetActivityByID(id)
	if err != nil {
		return err
	}
	return s.repo.DeleteActivity(actorID, prev)
}
