package services

import (
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// WorkerService concentra regras de cadastro de pessoas e vínculo com contas.
type WorkerService struct {
	repo *repositories.Repository
}

// NewWorkerService cria o serviço de pessoas.
func NewWorkerService(repo *repositories.Repository) *WorkerService {
	return &WorkerService{repo: repo}
}

func (s *WorkerService) List(orgID, workerType, status string) ([]models.Worker, error) {
	return s.repo.ListWorkers(
		strings.TrimSpace(orgID),
		strings.ToLower(strings.TrimSpace(workerType)),
		strings.ToLower(strings.TrimSpace(status)),
	)
}

func (s *WorkerService) GetByID(id string) (models.Worker, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Worker{}, validationError("id da pessoa é obrigatório")
	}
	return s.repo.GetWorkerByID(id)
}

func (s *WorkerService) Create(actorID string, input models.WorkerInput) (models.Worker, error) {
	worker, err := normalizeWorkerInput(input)
	if err != nil {
		return models.Worker{}, err
	}
	return s.repo.CreateWorker(actorID, worker)
}

func (s *WorkerService) Update(actorID, id string, input models.WorkerInput) (models.Worker, error) {
	previous, err := s.repo.GetWorkerByID(strings.TrimSpace(id))
	if err != nil {
		return models.Worker{}, err
	}
	next, err := normalizeWorkerInput(input)
	if err != nil {
		return models.Worker{}, err
	}
	next.ID = previous.ID
	return s.repo.UpdateWorker(actorID, previous, next)
}

func (s *WorkerService) Delete(actorID, id string) error {
	previous, err := s.repo.GetWorkerByID(strings.TrimSpace(id))
	if err != nil {
		return err
	}
	return s.repo.DeleteWorker(actorID, previous)
}

// LinkUser valida os identificadores antes de vincular explicitamente trabalhador e conta.
func (s *WorkerService) LinkUser(workerID, userID string) error {
	workerID = strings.TrimSpace(workerID)
	userID = strings.TrimSpace(userID)
	if workerID == "" || userID == "" {
		return validationError("worker_id e user_id são obrigatórios")
	}
	return s.repo.LinkWorkerUser(workerID, userID)
}

func normalizeWorkerInput(input models.WorkerInput) (models.Worker, error) {
	name := strings.TrimSpace(input.Name)
	workerType := strings.ToLower(strings.TrimSpace(input.WorkerType))
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status == "" {
		status = "active"
	}
	if name == "" {
		return models.Worker{}, validationError("nome da pessoa é obrigatório")
	}
	if workerType != "internal" && workerType != "contractor" && workerType != "client" {
		return models.Worker{}, validationError("tipo permitido: internal, contractor ou client")
	}
	if status != "active" && status != "inactive" {
		return models.Worker{}, validationError("status permitido: active ou inactive")
	}

	var orgID, clientID *string
	if input.OrganizationID != nil && strings.TrimSpace(*input.OrganizationID) != "" {
		value := strings.TrimSpace(*input.OrganizationID)
		orgID = &value
	}
	if input.ClientID != nil && strings.TrimSpace(*input.ClientID) != "" {
		value := strings.TrimSpace(*input.ClientID)
		clientID = &value
	}
	if workerType == "client" {
		if clientID == nil {
			return models.Worker{}, validationError("client_id é obrigatório para representante de cliente")
		}
		orgID = nil
	} else {
		if orgID == nil {
			return models.Worker{}, validationError("organization_id é obrigatório para pessoa própria ou terceirizada")
		}
		clientID = nil
	}

	return models.Worker{
		OrganizationID: orgID,
		ClientID:       clientID,
		Name:           name,
		Document:       strings.TrimSpace(input.Document),
		JobTitle:       strings.TrimSpace(input.JobTitle),
		WorkerType:     workerType,
		Status:         status,
	}, nil
}
