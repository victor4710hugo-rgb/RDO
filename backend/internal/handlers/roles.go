package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// RolesHandler traduz requisições HTTP de /api/v1/roles e /api/v1/permissions.
type RolesHandler struct {
	service *services.RoleService
}

// NewRolesHandler cria o handler de papéis com o serviço injetado.
func NewRolesHandler(service *services.RoleService) *RolesHandler {
	return &RolesHandler{service: service}
}

func mapRoleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation), errors.Is(err, repositories.ErrUnknownPermission):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbiddenAction):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, repositories.ErrRoleNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrRoleNameExists), errors.Is(err, repositories.ErrRoleInUse):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar papel")
	}
}

func actorIDFromRequest(r *http.Request) string {
	if claims, ok := ClaimsFromContext(r.Context()); ok {
		return claims.UserID
	}
	return ""
}

// ListPermissions atende GET /api/v1/permissions.
func (h *RolesHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	perms, err := h.service.ListPermissions()
	if err != nil {
		mapRoleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, perms)
}

// List atende GET /api/v1/roles.
func (h *RolesHandler) List(w http.ResponseWriter, r *http.Request) {
	roles, err := h.service.List()
	if err != nil {
		mapRoleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, roles)
}

// GetByID atende GET /api/v1/roles/{id}.
func (h *RolesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	role, err := h.service.GetByID(r.PathValue("id"))
	if err != nil {
		mapRoleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, role)
}

// Create atende POST /api/v1/roles e retorna 201 Created.
func (h *RolesHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.RoleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	role, err := h.service.Create(actorIDFromRequest(r), in)
	if err != nil {
		mapRoleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, role)
}

// Update atende PUT /api/v1/roles/{id}.
func (h *RolesHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in models.RoleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	role, err := h.service.Update(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapRoleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, role)
}

// Delete atende DELETE /api/v1/roles/{id}.
func (h *RolesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapRoleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
