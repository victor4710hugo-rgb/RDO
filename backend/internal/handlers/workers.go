package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// WorkersHandler expõe operações controladas de vínculo de contas com trabalhadores.
type WorkersHandler struct {
	service *services.WorkerService
}

// NewWorkersHandler cria o handler de trabalhadores com o serviço injetado.
func NewWorkersHandler(service *services.WorkerService) *WorkersHandler {
	return &WorkersHandler{service: service}
}

// LinkUser vincula um trabalhador existente a uma conta de usuário.
func (h *WorkersHandler) LinkUser(w http.ResponseWriter, r *http.Request) {
	var input models.WorkerUserLinkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	userID := strings.TrimSpace(input.UserID)
	if err := h.service.LinkUser(r.PathValue("id"), userID); err != nil {
		switch {
		case errors.Is(err, services.ErrValidation):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, repositories.ErrWorkerNotFound),
			errors.Is(err, repositories.ErrWorkerUserNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, repositories.ErrWorkerUserAlreadySet):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "erro interno ao vincular usuário ao trabalhador")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"worker_id": r.PathValue("id"),
		"user_id":   userID,
	})
}
