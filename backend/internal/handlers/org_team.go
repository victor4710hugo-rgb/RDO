package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

type OrgTeamHandler struct {
	service *services.OrgTeamService
}

func NewOrgTeamHandler(service *services.OrgTeamService) *OrgTeamHandler {
	return &OrgTeamHandler{service: service}
}

func mapOrgTeamError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation),
		errors.Is(err, repositories.ErrInvalidOperationRef),
		errors.Is(err, repositories.ErrInvalidTeamMemberPeriod):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrOrgNotFound),
		errors.Is(err, repositories.ErrTeamNotFound),
		errors.Is(err, repositories.ErrTeamMemberNotFound),
		errors.Is(err, repositories.ErrWorkerNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrMemberAlreadyActive):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar cadastro")
	}
}

func (h *OrgTeamHandler) ListOrganizations(w http.ResponseWriter, _ *http.Request) {
	items, err := h.service.ListOrganizations()
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *OrgTeamHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var input models.OrganizationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateOrganization(actorIDFromRequest(r), input)
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OrgTeamHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	var input models.OrganizationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.UpdateOrganization(actorIDFromRequest(r), r.PathValue("id"), input)
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OrgTeamHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var input models.TeamInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateTeam(actorIDFromRequest(r), input)
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OrgTeamHandler) UpdateTeam(w http.ResponseWriter, r *http.Request) {
	var input models.TeamInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.UpdateTeam(actorIDFromRequest(r), r.PathValue("id"), input)
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OrgTeamHandler) DeleteTeam(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteTeam(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapOrgTeamError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
