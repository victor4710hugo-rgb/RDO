package services

import (
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// DashboardService entrega indicadores percentuais relativos da operação.
type DashboardService struct {
	repo *repositories.Repository
}

func NewDashboardService(repo *repositories.Repository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetHealthRatios(userID, role string) (models.HealthRatiosResponse, error) {
	return s.repo.GetDashboardHealthRatios(userID, role)
}
