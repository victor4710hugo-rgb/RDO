package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// SyncHandler traduz requisições HTTP de /api/v1/sync/* para o SyncService.
type SyncHandler struct {
	service *services.SyncService
}

// NewSyncHandler cria o handler de sincronização com o serviço injetado.
func NewSyncHandler(service *services.SyncService) *SyncHandler {
	return &SyncHandler{service: service}
}

func mapSyncError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation), errors.Is(err, repositories.ErrInvalidProject):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrConflictNotFound), errors.Is(err, repositories.ErrFieldReportNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrConflictAlreadyResolved),
		errors.Is(err, repositories.ErrVersionConflict),
		errors.Is(err, repositories.ErrFieldReportLocked):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno na sincronização")
	}
}

// Pull atende GET /api/v1/sync/pull?since=...
func (h *SyncHandler) Pull(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	resp, err := h.service.Pull(claims.UserID, claims.Role, r.URL.Query().Get("since"))
	if err != nil {
		mapSyncError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// Push atende POST /api/v1/sync/push processando a fila offline sem sobrescrita silenciosa.
func (h *SyncHandler) Push(w http.ResponseWriter, r *http.Request) {
	var req models.SyncPushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	resp, err := h.service.Push(actorIDFromRequest(r), req)
	if err != nil {
		mapSyncError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// Conflicts atende GET /api/v1/sync/conflicts listando conflitos pendentes.
func (h *SyncHandler) Conflicts(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.ListConflicts()
	if err != nil {
		mapSyncError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// ResolveConflict atende POST /api/v1/sync/conflicts/{id}/resolve.
func (h *SyncHandler) ResolveConflict(w http.ResponseWriter, r *http.Request) {
	var in models.ResolveConflictInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	resolved, err := h.service.ResolveConflict(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapSyncError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resolved)
}
