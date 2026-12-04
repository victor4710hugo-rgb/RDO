package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/database"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestAssignmentRoutesAndHistoryViews(t *testing.T) {
	mux, db, _, _, adminToken, _ := setupTestRouterWithDB(t)
	if err := database.Seed(db); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	nowText := now.Format(time.RFC3339)
	if _, err := db.Exec(`
		INSERT INTO workers (id,order_number,name,worker_type,status,created_at,updated_at)
		VALUES ('worker-route','PES-9901','Colíder','internal','active',?,?)
	`, nowText, nowText); err != nil {
		t.Fatalf("criar worker de teste: %v", err)
	}

	workerID := "worker-route"
	startDate := now.AddDate(0, 0, -1).Format("02/01/2006")
	extendDate := now.AddDate(0, 0, 10)
	closeDate := now.AddDate(0, 0, 20)
	createBody, err := json.Marshal(models.AssignmentInput{
		WorkerID:       &workerID,
		AssignmentRole: "co_leader",
		StartDate:      startDate,
	})
	if err != nil {
		t.Fatal(err)
	}
	createdResponse := doJSONReq(
		mux, http.MethodPost, "/api/v1/work-orders/os-001/assignments", adminToken, createBody,
	)
	if createdResponse.Code != http.StatusCreated {
		t.Fatalf("criar colíder: esperado 201, obtido %d (%s)", createdResponse.Code, createdResponse.Body.String())
	}
	var created models.Assignment
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificar alocação criada: %v", err)
	}
	if created.AssignmentRole != "co_leader" || created.TargetType != "work_order" {
		t.Fatalf("alocação criada com dados incorretos: %+v", created)
	}

	extendDateInput := extendDate.Format("02/01/2006")
	extendBody, err := json.Marshal(models.ExtendAssignmentInput{EndDate: &extendDateInput})
	if err != nil {
		t.Fatal(err)
	}
	extendPath := fmt.Sprintf("/api/v1/work-orders/os-001/assignments/%s/extend", created.ID)
	extendedResponse := doJSONReq(mux, http.MethodPatch, extendPath, adminToken, extendBody)
	if extendedResponse.Code != http.StatusOK {
		t.Fatalf("prorrogar colíder: esperado 200, obtido %d (%s)", extendedResponse.Code, extendedResponse.Body.String())
	}
	var extended models.Assignment
	if err := json.Unmarshal(extendedResponse.Body.Bytes(), &extended); err != nil {
		t.Fatalf("decodificar alocação prorrogada: %v", err)
	}
	if extended.EndDate == nil || *extended.EndDate != extendDate.Format("2006-01-02") {
		t.Fatalf("end_date prorrogado incorreto: %+v", extended.EndDate)
	}

	closeBody, err := json.Marshal(models.CloseAssignmentInput{EndDate: closeDate.Format("02/01/2006")})
	if err != nil {
		t.Fatal(err)
	}
	closePath := fmt.Sprintf("/api/v1/work-orders/os-001/assignments/%s/close", created.ID)
	closedResponse := doJSONReq(mux, http.MethodPatch, closePath, adminToken, closeBody)
	if closedResponse.Code != http.StatusOK {
		t.Fatalf("encerrar colíder: esperado 200, obtido %d (%s)", closedResponse.Code, closedResponse.Body.String())
	}

	listResponse := doJSONReq(mux, http.MethodGet, "/api/v1/work-orders/os-001/assignments", adminToken, nil)
	var assignments []models.Assignment
	if listResponse.Code != http.StatusOK || json.Unmarshal(listResponse.Body.Bytes(), &assignments) != nil ||
		len(assignments) != 1 || assignments[0].EndDate == nil ||
		*assignments[0].EndDate != closeDate.Format("2006-01-02") {
		t.Fatalf("histórico da alocação não preservado: %d (%s)", listResponse.Code, listResponse.Body.String())
	}

	activityBody, err := json.Marshal(models.AssignmentInput{
		WorkerID:       &workerID,
		AssignmentRole: "executor",
		StartDate:      startDate,
	})
	if err != nil {
		t.Fatal(err)
	}
	activityCreate := doJSONReq(
		mux, http.MethodPost, "/api/v1/activities/act-001/assignments", adminToken, activityBody,
	)
	if activityCreate.Code != http.StatusCreated {
		t.Fatalf("criar alocação da atividade: esperado 201, obtido %d (%s)", activityCreate.Code, activityCreate.Body.String())
	}
	var activityAssignment models.Assignment
	if err := json.Unmarshal(activityCreate.Body.Bytes(), &activityAssignment); err != nil {
		t.Fatalf("decodificar alocação da atividade: %v", err)
	}
	activityExtendPath := fmt.Sprintf("/api/v1/activities/act-001/assignments/%s/extend", activityAssignment.ID)
	if response := doJSONReq(mux, http.MethodPatch, activityExtendPath, adminToken, extendBody); response.Code != http.StatusOK {
		t.Fatalf("prorrogar alocação da atividade: esperado 200, obtido %d (%s)", response.Code, response.Body.String())
	}
	activityClosePath := fmt.Sprintf("/api/v1/activities/act-001/assignments/%s/close", activityAssignment.ID)
	if response := doJSONReq(mux, http.MethodPatch, activityClosePath, adminToken, closeBody); response.Code != http.StatusOK {
		t.Fatalf("encerrar alocação da atividade: esperado 200, obtido %d (%s)", response.Code, response.Body.String())
	}
	activityList := doJSONReq(mux, http.MethodGet, "/api/v1/activities/act-001/assignments", adminToken, nil)
	var activityAssignments []models.Assignment
	if activityList.Code != http.StatusOK || json.Unmarshal(activityList.Body.Bytes(), &activityAssignments) != nil ||
		len(activityAssignments) != 1 {
		t.Fatalf("listar alocações da atividade: %d (%s)", activityList.Code, activityList.Body.String())
	}

	if _, err := db.Exec(`UPDATE work_orders SET status = 'completed' WHERE id = 'os-001'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE activities SET status = 'done' WHERE id = 'act-001'`); err != nil {
		t.Fatal(err)
	}
	for path, wantID := range map[string]string{
		"/api/v1/work-orders?view=history": "os-001",
		"/api/v1/activities?view=history":  "act-001",
	} {
		response := doJSONReq(mux, http.MethodGet, path, adminToken, nil)
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s: esperado 200, obtido %d (%s)", path, response.Code, response.Body.String())
		}
		var items []struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &items); err != nil {
			t.Fatalf("decodificar %s: %v", path, err)
		}
		found := false
		for _, item := range items {
			found = found || item.ID == wantID
		}
		if !found {
			t.Fatalf("GET %s não retornou %s", path, wantID)
		}
	}

	invalidView := doJSONReq(mux, http.MethodGet, "/api/v1/work-orders?view=invalid", adminToken, nil)
	if invalidView.Code != http.StatusBadRequest {
		t.Fatalf("view inválida: esperado 400, obtido %d (%s)", invalidView.Code, invalidView.Body.String())
	}
}
