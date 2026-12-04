package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func (h *OrgTeamHandler) ListTeamMembers(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListTeamMembers(r.PathValue("id"))
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *OrgTeamHandler) AddTeamMember(w http.ResponseWriter, r *http.Request) {
	var input models.TeamMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	member, err := h.service.AddTeamMember(actorIDFromRequest(r), r.PathValue("id"), input)
	if err != nil {
		mapOrgTeamError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, member)
}

func (h *OrgTeamHandler) CloseTeamMember(w http.ResponseWriter, r *http.Request) {
	var input models.CloseTeamMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := h.service.CloseTeamMember(
		actorIDFromRequest(r), r.PathValue("id"), r.PathValue("memberId"), input,
	); err != nil {
		mapOrgTeamError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
