package router_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestOperationsCRUDAndRBAC(t *testing.T) {
	mux, _, adminToken, gerenteToken := setupTestRouter(t)

	// Gerente (sem *.write por padrão) recebe 403 ao tentar criar cliente/projeto/OS/atividade
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/clients", gerenteToken, []byte(`{"name":"X"}`)), http.StatusForbidden)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/projects", gerenteToken, []byte(`{"client_id":"cli-1","name":"P"}`)), http.StatusForbidden)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/work-orders", gerenteToken, []byte(`{"project_id":"p1","number":"OS-1","title":"T"}`)), http.StatusForbidden)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/activities", gerenteToken, []byte(`{"work_order_id":"o1","title":"A"}`)), http.StatusForbidden)

	// 1. Criar cliente -> 201
	recCli := doJSONReq(mux, http.MethodPost, "/api/v1/clients", adminToken, []byte(`{"name":"Indústria Beta Ltda"}`))
	if recCli.Code != http.StatusCreated {
		t.Fatalf("POST /clients: esperado 201, obtido %d (%s)", recCli.Code, recCli.Body.String())
	}
	var client models.Client
	_ = json.Unmarshal(recCli.Body.Bytes(), &client)

	// 2. Projeto com datas invertidas ou cliente inexistente -> 400
	badProjDate := []byte(`{"client_id":"` + client.ID + `","name":"Obra X","start_date":"2026-12-10","end_date":"2026-12-01"}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/projects", adminToken, badProjDate), http.StatusBadRequest)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/projects", adminToken, []byte(`{"client_id":"cli-inexistente","name":"Obra Y"}`)), http.StatusBadRequest)

	// Criar e editar projeto
	projBody := []byte(`{"client_id":"` + client.ID + `","name":"Planta Sul","workforce_control_mode":"both","status":"in_progress","start_date":"2026-12-01","end_date":"2026-12-30"}`)
	recProj := doJSONReq(mux, http.MethodPost, "/api/v1/projects", adminToken, projBody)
	if recProj.Code != http.StatusCreated {
		t.Fatalf("POST /projects: esperado 201, obtido %d (%s)", recProj.Code, recProj.Body.String())
	}
	var proj models.Project
	_ = json.Unmarshal(recProj.Body.Bytes(), &proj)

	projEdit := []byte(`{"client_id":"` + client.ID + `","name":"Planta Sul Fase 2","workforce_control_mode":"aggregate","status":"on_hold"}`)
	if r := doJSONReq(mux, http.MethodPut, "/api/v1/projects/"+proj.ID, adminToken, projEdit); r.Code != http.StatusOK {
		t.Fatalf("PUT /projects: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}

	// 3. Criar OS, testar duplicidade (409) e atualizar
	woBody := []byte(`{"project_id":"` + proj.ID + `","number":"OS-2026-100","title":"Tubulação Principal","priority":"high","status":"in_progress"}`)
	recWO := doJSONReq(mux, http.MethodPost, "/api/v1/work-orders", adminToken, woBody)
	if recWO.Code != http.StatusCreated {
		t.Fatalf("POST /work-orders: esperado 201, obtido %d (%s)", recWO.Code, recWO.Body.String())
	}
	var wo models.WorkOrder
	_ = json.Unmarshal(recWO.Body.Bytes(), &wo)

	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/work-orders", adminToken, woBody), http.StatusConflict)

	woEdit := []byte(`{"project_id":"` + proj.ID + `","number":"OS-2026-100","title":"Tubulação Principal Rev 2","priority":"critical","status":"blocked"}`)
	if r := doJSONReq(mux, http.MethodPut, "/api/v1/work-orders/"+wo.ID, adminToken, woEdit); r.Code != http.StatusOK {
		t.Fatalf("PUT /work-orders: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}

	// 4. Atividade com progresso inválido -> 400; válida -> 201 -> PUT -> DELETE (soft delete)
	badAct := []byte(`{"work_order_id":"` + wo.ID + `","title":"Solda","actual_progress":120}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/activities", adminToken, badAct), http.StatusBadRequest)

	actBody := []byte(`{"work_order_id":"` + wo.ID + `","title":"Soldagem linha 1","priority":"high","status":"in_progress","planned_progress":50,"actual_progress":35}`)
	recAct := doJSONReq(mux, http.MethodPost, "/api/v1/activities", adminToken, actBody)
	if recAct.Code != http.StatusCreated {
		t.Fatalf("POST /activities: esperado 201, obtido %d (%s)", recAct.Code, recAct.Body.String())
	}
	var act models.Activity
	_ = json.Unmarshal(recAct.Body.Bytes(), &act)

	// Soft delete em cascata lógica inversa e verificação de remoção das listagens
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/activities/"+act.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("DELETE /activities: esperado 204, obtido %d", r.Code)
	}
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/work-orders/"+wo.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("DELETE /work-orders: esperado 204, obtido %d", r.Code)
	}
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/projects/"+proj.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("DELETE /projects: esperado 204, obtido %d", r.Code)
	}
	assertJSONError(t, doJSONReq(mux, http.MethodDelete, "/api/v1/projects/"+proj.ID, adminToken, nil), http.StatusNotFound)
}
