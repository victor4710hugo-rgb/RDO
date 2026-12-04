package handlers

import (
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

type DashboardHandler struct {
	service *services.DashboardService
}

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) HealthRatios(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	ratios, err := h.service.GetHealthRatios(claims.UserID, claims.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao calcular indicadores")
		return
	}
	writeJSON(w, http.StatusOK, ratios)
}
