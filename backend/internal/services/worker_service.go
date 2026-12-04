package services

import (
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// WorkerService concentra validações de negócio dos vínculos entre trabalhadores e contas.
type WorkerService struct {
	repo *repositories.Repository
}

// NewWorkerService cria o serviço para os registros de trabalhadores existentes.
func NewWorkerService(repo *repositories.Repository) *WorkerService {
	return &WorkerService{repo: repo}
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
