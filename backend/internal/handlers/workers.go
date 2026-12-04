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

func mapWorkerError(w http.ResponseWriter, err error, internalMessage string) {
	switch {
	case errors.Is(err, services.ErrValidation),
		errors.Is(err, repositories.ErrInvalidOperationRef):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrWorkerNotFound),
		errors.Is(err, repositories.ErrWorkerUserNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrWorkerUserAlreadySet):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, internalMessage)
	}
}

func (h *WorkersHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := h.service.List(q.Get("organization_id"), q.Get("worker_type"), q.Get("status"))
	if err != nil {
		mapWorkerError(w, err, "erro interno ao processar trabalhador")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *WorkersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.GetByID(r.PathValue("id"))
	if err != nil {
		mapWorkerError(w, err, "erro interno ao processar trabalhador")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *WorkersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.WorkerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.Create(actorIDFromRequest(r), input)
	if err != nil {
		mapWorkerError(w, err, "erro interno ao processar trabalhador")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *WorkersHandler) Update(w http.ResponseWriter, r *http.Request) {
	var input models.WorkerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.Update(actorIDFromRequest(r), r.PathValue("id"), input)
	if err != nil {
		mapWorkerError(w, err, "erro interno ao processar trabalhador")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *WorkersHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapWorkerError(w, err, "erro interno ao processar trabalhador")
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
		mapWorkerError(w, err, "erro interno ao vincular usuário ao trabalhador")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"worker_id": r.PathValue("id"),
		"user_id":   userID,
	})
}
