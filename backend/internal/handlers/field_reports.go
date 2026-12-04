package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// FieldReportsHandler traduz requisições HTTP de /api/v1/field-reports para o FieldReportService.
type FieldReportsHandler struct {
	service *services.FieldReportService
}

// NewFieldReportsHandler cria o handler de RDO com o serviço injetado.
func NewFieldReportsHandler(service *services.FieldReportService) *FieldReportsHandler {
	return &FieldReportsHandler{service: service}
}

func mapFieldReportError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation),
		errors.Is(err, repositories.ErrInvalidProject),
		errors.Is(err, repositories.ErrActivityProjectMismatch),
		errors.Is(err, repositories.ErrTargetClosedForUpdates):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbiddenAction):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, repositories.ErrFieldReportNotFound),
		errors.Is(err, repositories.ErrActivityNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrVersionConflict),
		errors.Is(err, repositories.ErrReportNumberExists),
		errors.Is(err, repositories.ErrFieldReportLocked):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar RDO")
	}
}

// List atende GET /api/v1/field-reports retornando 200 OK ou 500 JSON padronizado.
func (h *FieldReportsHandler) List(w http.ResponseWriter, r *http.Request) {
	reports, err := h.service.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao listar RDOs")
		return
	}
	writeJSON(w, http.StatusOK, reports)
}

// GetByID atende GET /api/v1/field-reports/{id} retornando o RDO completo com relações.
func (h *FieldReportsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetByID(r.PathValue("id"))
	if err != nil {
		mapFieldReportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// Upsert atende POST /api/v1/field-reports retornando 201 na criação (v1) e 200 na atualização (v2+).
func (h *FieldReportsHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	var report models.FieldReport
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	saved, err := h.service.Upsert(actorIDFromRequest(r), report)
	if err != nil {
		mapFieldReportError(w, err)
		return
	}

	status := http.StatusOK
	if saved.Version == 1 {
		status = http.StatusCreated
	}
	writeJSON(w, status, saved)
}

// TransitionStatus atende POST /api/v1/field-reports/{id}/status validando rdo.write e rdo.approve.
func (h *FieldReportsHandler) TransitionStatus(w http.ResponseWriter, r *http.Request) {
	var in models.FieldReportStatusInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	var actorID string
	var canWrite, canApprove bool
	if claims, ok := ClaimsFromContext(r.Context()); ok {
		actorID = claims.UserID
		isAdmin := strings.EqualFold(claims.Role, "admin")
		canWrite = isAdmin || slices.Contains(claims.Permissions, "rdo.write")
		canApprove = isAdmin || slices.Contains(claims.Permissions, "rdo.approve")
	}

	saved, err := h.service.TransitionStatus(actorID, canWrite, canApprove, r.PathValue("id"), in)
	if err != nil {
		mapFieldReportError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}
