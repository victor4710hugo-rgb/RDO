package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

type AssignmentsHandler struct {
	service *services.AssignmentService
}

func NewAssignmentsHandler(service *services.AssignmentService) *AssignmentsHandler {
	return &AssignmentsHandler{service: service}
}

func mapAssignmentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrWorkOrderNotFound),
		errors.Is(err, repositories.ErrActivityNotFound),
		errors.Is(err, repositories.ErrWorkerNotFound),
		errors.Is(err, repositories.ErrTeamNotFound),
		errors.Is(err, repositories.ErrAssignmentNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrDuplicateAssignment),
		errors.Is(err, repositories.ErrTargetClosedForUpdates):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar alocação")
	}
}

func (h *AssignmentsHandler) ListWorkOrderAssignments(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListWorkOrderAssignments(r.PathValue("id"))
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AssignmentsHandler) CreateWorkOrderAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.AssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	item, err := h.service.CreateWorkOrderAssignment(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *AssignmentsHandler) ExtendWorkOrderAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.ExtendAssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	item, err := h.service.ExtendWorkOrderAssignment(
		actorIDFromRequest(r), r.PathValue("id"), r.PathValue("assignmentId"), in,
	)
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AssignmentsHandler) CloseWorkOrderAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.CloseAssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.service.CloseWorkOrderAssignment(
		actorIDFromRequest(r), r.PathValue("id"), r.PathValue("assignmentId"), in,
	); err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (h *AssignmentsHandler) ListActivityAssignments(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListActivityAssignments(r.PathValue("id"))
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AssignmentsHandler) CreateActivityAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.AssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	item, err := h.service.CreateActivityAssignment(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *AssignmentsHandler) ExtendActivityAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.ExtendAssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	item, err := h.service.ExtendActivityAssignment(
		actorIDFromRequest(r), r.PathValue("id"), r.PathValue("assignmentId"), in,
	)
	if err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *AssignmentsHandler) CloseActivityAssignment(w http.ResponseWriter, r *http.Request) {
	var in models.CloseAssignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.service.CloseActivityAssignment(
		actorIDFromRequest(r), r.PathValue("id"), r.PathValue("assignmentId"), in,
	); err != nil {
		mapAssignmentError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}
