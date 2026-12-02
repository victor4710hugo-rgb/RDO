package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func (h *OperationsHandler) CreateClient(w http.ResponseWriter, r *http.Request) {
	var in models.CreateClientInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateClient(actorIDFromRequest(r), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OperationsHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var in models.ProjectInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateProject(actorIDFromRequest(r), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OperationsHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	var in models.ProjectInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.UpdateProject(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OperationsHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteProject(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapOperationError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *OperationsHandler) CreateWorkOrder(w http.ResponseWriter, r *http.Request) {
	var in models.WorkOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateWorkOrder(actorIDFromRequest(r), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OperationsHandler) UpdateWorkOrder(w http.ResponseWriter, r *http.Request) {
	var in models.WorkOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.UpdateWorkOrder(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OperationsHandler) DeleteWorkOrder(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteWorkOrder(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapOperationError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *OperationsHandler) CreateActivity(w http.ResponseWriter, r *http.Request) {
	var in models.ActivityInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	created, err := h.service.CreateActivity(actorIDFromRequest(r), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *OperationsHandler) UpdateActivity(w http.ResponseWriter, r *http.Request) {
	var in models.ActivityInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	updated, err := h.service.UpdateActivity(actorIDFromRequest(r), r.PathValue("id"), in)
	if err != nil {
		mapOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *OperationsHandler) DeleteActivity(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteActivity(actorIDFromRequest(r), r.PathValue("id")); err != nil {
		mapOperationError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
