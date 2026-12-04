package router_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestWorkforceManagementRoutes(t *testing.T) {
	mux, _, _, _, adminToken, _ := setupTestRouterWithDB(t)
	orgResponse := doJSONReq(mux, http.MethodPost, "/api/v1/organizations", adminToken,
		[]byte(`{"name":"Construtora","organization_type":"internal"}`))
	if orgResponse.Code != http.StatusCreated {
		t.Fatalf("criar organização: %d (%s)", orgResponse.Code, orgResponse.Body.String())
	}
	var org models.Organization
	if err := json.Unmarshal(orgResponse.Body.Bytes(), &org); err != nil {
		t.Fatal(err)
	}
	if response := doJSONReq(mux, http.MethodGet, "/api/v1/organizations", adminToken, nil); response.Code != http.StatusOK {
		t.Fatalf("listar organizações: %d (%s)", response.Code, response.Body.String())
	}
	orgUpdate := doJSONReq(mux, http.MethodPut, "/api/v1/organizations/"+org.ID, adminToken,
		[]byte(`{"name":"Construtora atualizada","organization_type":"internal"}`))
	if orgUpdate.Code != http.StatusOK {
		t.Fatalf("atualizar organização: %d (%s)", orgUpdate.Code, orgUpdate.Body.String())
	}
	invalidWorker := doJSONReq(mux, http.MethodPost, "/api/v1/workers", adminToken,
		[]byte(`{"name":"Pessoa","worker_type":"unknown","organization_id":"`+org.ID+`"}`))
	if invalidWorker.Code != http.StatusBadRequest {
		t.Fatalf("tipo inválido de pessoa: esperado 400, obtido %d", invalidWorker.Code)
	}

	workerBody := []byte(`{"name":"Pessoa","worker_type":"internal","organization_id":"` + org.ID + `"}`)
	workerResponse := doJSONReq(mux, http.MethodPost, "/api/v1/workers", adminToken, workerBody)
	if workerResponse.Code != http.StatusCreated {
		t.Fatalf("criar pessoa: %d (%s)", workerResponse.Code, workerResponse.Body.String())
	}
	var worker models.Worker
	if err := json.Unmarshal(workerResponse.Body.Bytes(), &worker); err != nil {
		t.Fatal(err)
	}
	if worker.OrderNumber != "PES-0001" || worker.UserID != nil {
		t.Fatalf("cadastro de pessoa incorreto: %+v", worker)
	}
	if response := doJSONReq(mux, http.MethodGet, "/api/v1/workers/"+worker.ID, adminToken, nil); response.Code != http.StatusOK {
		t.Fatalf("consultar pessoa: %d (%s)", response.Code, response.Body.String())
	}
	workerUpdate := doJSONReq(mux, http.MethodPut, "/api/v1/workers/"+worker.ID, adminToken,
		[]byte(`{"name":"Pessoa atualizada","worker_type":"internal","organization_id":"`+org.ID+`"}`))
	var updatedWorker models.Worker
	if workerUpdate.Code != http.StatusOK || json.Unmarshal(workerUpdate.Body.Bytes(), &updatedWorker) != nil ||
		updatedWorker.OrderNumber != worker.OrderNumber || updatedWorker.Name != "Pessoa atualizada" {
		t.Fatalf("atualizar pessoa preservando matrícula: %d (%s)", workerUpdate.Code, workerUpdate.Body.String())
	}

	teamBody := []byte(`{"name":"Equipe A","team_type":"internal","organization_id":"` + org.ID + `"}`)
	teamResponse := doJSONReq(mux, http.MethodPost, "/api/v1/teams", adminToken, teamBody)
	if teamResponse.Code != http.StatusCreated {
		t.Fatalf("criar equipe: %d (%s)", teamResponse.Code, teamResponse.Body.String())
	}
	var team models.Team
	if err := json.Unmarshal(teamResponse.Body.Bytes(), &team); err != nil {
		t.Fatal(err)
	}
	teamUpdate := doJSONReq(mux, http.MethodPut, "/api/v1/teams/"+team.ID, adminToken,
		[]byte(`{"name":"Equipe atualizada","team_type":"internal","organization_id":"`+org.ID+`"}`))
	if teamUpdate.Code != http.StatusOK {
		t.Fatalf("atualizar equipe: %d (%s)", teamUpdate.Code, teamUpdate.Body.String())
	}
	startDate := time.Now().UTC().AddDate(0, 0, -1).Format("02/01/2006")
	memberBody, err := json.Marshal(models.TeamMemberInput{
		WorkerID: worker.ID, MemberRole: "executor", StartDate: startDate,
	})
	if err != nil {
		t.Fatal(err)
	}
	memberResponse := doJSONReq(mux, http.MethodPost, "/api/v1/teams/"+team.ID+"/members", adminToken, memberBody)
	if memberResponse.Code != http.StatusCreated {
		t.Fatalf("adicionar pessoa à equipe: %d (%s)", memberResponse.Code, memberResponse.Body.String())
	}
	var member models.TeamMember
	if err := json.Unmarshal(memberResponse.Body.Bytes(), &member); err != nil {
		t.Fatal(err)
	}
	duplicate := doJSONReq(mux, http.MethodPost, "/api/v1/teams/"+team.ID+"/members", adminToken, memberBody)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("vínculo duplicado: esperado 409, obtido %d", duplicate.Code)
	}
	if response := doJSONReq(mux, http.MethodPatch,
		"/api/v1/teams/"+team.ID+"/members/"+member.ID+"/close", adminToken, []byte("{")); response.Code != http.StatusBadRequest {
		t.Fatalf("JSON inválido de encerramento: esperado 400, obtido %d", response.Code)
	}
	closed := doJSONReq(mux, http.MethodPatch,
		"/api/v1/teams/"+team.ID+"/members/"+member.ID+"/close", adminToken, nil)
	if closed.Code != http.StatusNoContent {
		t.Fatalf("encerrar membro sem data: esperado 204, obtido %d (%s)", closed.Code, closed.Body.String())
	}
	history := doJSONReq(mux, http.MethodGet, "/api/v1/teams/"+team.ID+"/members", adminToken, nil)
	var members []models.TeamMember
	if history.Code != http.StatusOK || json.Unmarshal(history.Body.Bytes(), &members) != nil ||
		len(members) != 1 || members[0].EndDate == nil {
		t.Fatalf("consultar histórico da equipe: %d (%s)", history.Code, history.Body.String())
	}
	if response := doJSONReq(mux, http.MethodDelete, "/api/v1/teams/"+team.ID, adminToken, nil); response.Code != http.StatusNoContent {
		t.Fatalf("inativar equipe: %d (%s)", response.Code, response.Body.String())
	}
	if response := doJSONReq(mux, http.MethodDelete, "/api/v1/workers/"+worker.ID, adminToken, nil); response.Code != http.StatusNoContent {
		t.Fatalf("inativar pessoa: %d (%s)", response.Code, response.Body.String())
	}
	if response := doJSONReq(mux, http.MethodGet, "/api/v1/workers/"+worker.ID, adminToken, nil); response.Code != http.StatusNotFound {
		t.Fatalf("pessoa excluída logicamente: esperado 404, obtido %d", response.Code)
	}
	if response := doJSONReq(mux, http.MethodGet, "/api/v1/teams/"+team.ID+"/members", adminToken, nil); response.Code != http.StatusOK {
		t.Fatalf("consultar histórico da equipe: %d (%s)", response.Code, response.Body.String())
	}
	if response := doJSONReq(mux, http.MethodGet, "/api/v1/dashboard/health-ratios", adminToken, nil); response.Code != http.StatusOK {
		t.Fatalf("consultar indicadores: %d (%s)", response.Code, response.Body.String())
	}
}
