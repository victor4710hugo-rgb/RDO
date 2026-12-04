package handlers

import (
	"errors"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// OperationsHandler expõe consultas e CRUD operacional (clientes, projetos, OS, atividades e catálogos).
type OperationsHandler struct {
	service *services.OperationsService
}

// NewOperationsHandler cria o handler operacional com o serviço injetado.
func NewOperationsHandler(service *services.OperationsService) *OperationsHandler {
	return &OperationsHandler{service: service}
}

func mapOperationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrValidation), errors.Is(err, repositories.ErrInvalidOperationRef):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, repositories.ErrClientNotFound),
		errors.Is(err, repositories.ErrProjectNotFound),
		errors.Is(err, repositories.ErrWorkOrderNotFound),
		errors.Is(err, repositories.ErrActivityNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repositories.ErrWorkOrderNumberExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "erro interno ao processar operação")
	}
}

func (h *OperationsHandler) Clients(w http.ResponseWriter, r *http.Request) {
	clients, err := h.service.ListClients()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao listar clientes")
		return
	}
	writeJSON(w, http.StatusOK, clients)
}

func (h *OperationsHandler) Projects(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	projects, err := h.service.ListProjectsForActor(claims.UserID, claims.Role)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao listar projetos")
		return
	}
	writeJSON(w, http.StatusOK, projects)
}

func (h *OperationsHandler) WorkOrders(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	view := r.URL.Query().Get("view")
	orders, err := h.service.ListWorkOrdersForActorWithView(claims.UserID, claims.Role, view)
	if err != nil {
		if errors.Is(err, services.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "erro interno ao listar ordens de serviço")
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *OperationsHandler) Activities(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	view := r.URL.Query().Get("view")
	activities, err := h.service.ListActivitiesForActorWithView(claims.UserID, claims.Role, view)
	if err != nil {
		if errors.Is(err, services.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "erro interno ao listar atividades")
		return
	}
	writeJSON(w, http.StatusOK, activities)
}

func (h *OperationsHandler) Teams(w http.ResponseWriter, r *http.Request) {
	teams, err := h.service.ListTeams()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao listar equipes")
		return
	}
	writeJSON(w, http.StatusOK, teams)
}

func (h *OperationsHandler) ChecklistTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.service.ListChecklistTemplates()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro interno ao listar checklists")
		return
	}
	writeJSON(w, http.StatusOK, templates)
}
