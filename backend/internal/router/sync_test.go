package router_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestSyncPullPushConflictAndResolution(t *testing.T) {
	mux, adminToken := setupContractRouter(t)

	// 1. Pull inicial e validação de since inválido
	rPull := doJSONReq(mux, http.MethodGet, "/api/v1/sync/pull", adminToken, nil)
	if rPull.Code != http.StatusOK {
		t.Fatalf("GET /sync/pull: esperado 200, obtido %d (%s)", rPull.Code, rPull.Body.String())
	}
	var pullResp models.SyncPullResponse
	if err := json.Unmarshal(rPull.Body.Bytes(), &pullResp); err != nil || len(pullResp.Projects) == 0 {
		t.Fatalf("pull inicial deveria retornar projetos do seed (err=%v len=%d)", err, len(pullResp.Projects))
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/sync/pull?since=invalido", adminToken, nil), http.StatusBadRequest)

	// 2. Push offline cria RDO novo (v1) com status "synced"
	pushCreate := []byte(`{
		"device_id":"dev-android-1",
		"device_name":"Tablet Obra 01",
		"platform":"android",
		"items":[{
			"operation":"create",
			"field_report":{
				"id":"rdo-sync-1",
				"project_id":"proj-001",
				"report_number":"RDO-SYNC-001",
				"report_date":"2026-12-02",
				"weather_condition":"Ensolarado",
				"general_notes":"Versão inicial offline",
				"status":"draft",
				"version":1
			}
		}]
	}`)
	rPush1 := doJSONReq(mux, http.MethodPost, "/api/v1/sync/push", adminToken, pushCreate)
	if rPush1.Code != http.StatusOK {
		t.Fatalf("POST /sync/push create: esperado 200, obtido %d (%s)", rPush1.Code, rPush1.Body.String())
	}
	var push1Resp models.SyncPushResponse
	_ = json.Unmarshal(rPush1.Body.Bytes(), &push1Resp)
	if len(push1Resp.Results) != 1 || push1Resp.Results[0].Status != "synced" {
		t.Fatalf("esperado resultado synced, obtido %+v", push1Resp.Results)
	}

	// 3. Edição online leva servidor para v2
	onlineUpdate := []byte(`{"id":"rdo-sync-1","project_id":"proj-001","report_number":"RDO-SYNC-001","report_date":"2026-12-02","weather_condition":"Nublado","general_notes":"Versão servidor v2","status":"draft","version":1}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, onlineUpdate); r.Code != http.StatusOK {
		t.Fatalf("update online v1->v2: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}

	// 4. Dispositivo offline tenta enviar v1 defasada -> status "conflict" SEM sobrescrever servidor
	stalePush := []byte(`{
		"device_id":"dev-android-2",
		"platform":"android",
		"items":[{
			"operation":"update",
			"field_report":{
				"id":"rdo-sync-1",
				"project_id":"proj-001",
				"report_number":"RDO-SYNC-001",
				"report_date":"2026-12-02",
				"weather_condition":"Chuvoso",
				"general_notes":"Alteração offline do campo",
				"status":"draft",
				"version":1
			}
		}]
	}`)
	rPush2 := doJSONReq(mux, http.MethodPost, "/api/v1/sync/push", adminToken, stalePush)
	var push2Resp models.SyncPushResponse
	_ = json.Unmarshal(rPush2.Body.Bytes(), &push2Resp)
	if len(push2Resp.Results) != 1 || push2Resp.Results[0].Status != "conflict" || push2Resp.Results[0].ConflictID == "" {
		t.Fatalf("esperado conflito registrado, obtido %+v", push2Resp.Results)
	}
	conflictID := push2Resp.Results[0].ConflictID

	// Confirma que servidor continua intacto em v2 ("Versão servidor v2")
	rCheck := doJSONReq(mux, http.MethodGet, "/api/v1/field-reports/rdo-sync-1", adminToken, nil)
	var srv models.FieldReport
	_ = json.Unmarshal(rCheck.Body.Bytes(), &srv)
	if srv.Version != 2 || srv.GeneralNotes != "Versão servidor v2" {
		t.Fatalf("servidor foi sobrescrito indevidamente: v=%d notes=%q", srv.Version, srv.GeneralNotes)
	}

	// 5. GET /sync/conflicts lista conflito pendente; resolução apply_client promove para v3
	rConf := doJSONReq(mux, http.MethodGet, "/api/v1/sync/conflicts", adminToken, nil)
	var conflicts []models.SyncConflict
	_ = json.Unmarshal(rConf.Body.Bytes(), &conflicts)
	if len(conflicts) != 1 {
		t.Fatalf("esperado 1 conflito pendente, obtido %d", len(conflicts))
	}

	rResolve := doJSONReq(mux, http.MethodPost, "/api/v1/sync/conflicts/"+conflictID+"/resolve", adminToken, []byte(`{"resolution":"apply_client"}`))
	if rResolve.Code != http.StatusOK {
		t.Fatalf("resolver conflito apply_client: esperado 200, obtido %d (%s)", rResolve.Code, rResolve.Body.String())
	}

	rAfter := doJSONReq(mux, http.MethodGet, "/api/v1/field-reports/rdo-sync-1", adminToken, nil)
	var after models.FieldReport
	_ = json.Unmarshal(rAfter.Body.Bytes(), &after)
	if after.Version != 3 || after.GeneralNotes != "Alteração offline do campo" {
		t.Fatalf("apply_client não promoveu para v3: v=%d notes=%q", after.Version, after.GeneralNotes)
	}

	// Re-resolver conflito já resolvido -> 409 Conflict
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/sync/conflicts/"+conflictID+"/resolve", adminToken, []byte(`{"resolution":"keep_server"}`)), http.StatusConflict)
}
