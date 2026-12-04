package router_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/database"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestRelationalRDOAndGerenteApprovalFlow(t *testing.T) {
	mux, adminToken := setupContractRouter(t)
	db, err := database.Open()
	if err != nil {
		t.Fatalf("reabrir banco de teste: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// 1. Valida endpoints de catálogo (teams e checklist-templates)
	if r := doJSONReq(mux, http.MethodGet, "/api/v1/teams", adminToken, nil); r.Code != http.StatusOK {
		t.Fatalf("GET /teams: esperado 200, obtido %d", r.Code)
	}
	if r := doJSONReq(mux, http.MethodGet, "/api/v1/checklist-templates", adminToken, nil); r.Code != http.StatusOK {
		t.Fatalf("GET /checklist-templates: esperado 200, obtido %d", r.Code)
	}

	// 2. Cria papel "encarregado" (sem rdo.approve), usuário encarregado e usuário gerente (com rdo.approve)
	roleBody := []byte(`{"name":"encarregado","description":"Campo","permissions":["projects.read","work_orders.read","activities.read","rdo.read","rdo.write"]}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/roles", adminToken, roleBody); r.Code != http.StatusCreated {
		t.Fatalf("criar papel encarregado: %d (%s)", r.Code, r.Body.String())
	}
	encBody := []byte(`{"name":"Encarregado 1","email":"enc@test.local","password":"password123","role":"encarregado"}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/users", adminToken, encBody); r.Code != http.StatusCreated {
		t.Fatalf("criar encarregado: %d (%s)", r.Code, r.Body.String())
	}
	gerBody := []byte(`{"name":"Gerente Obra","email":"ger@test.local","password":"password123","role":"gerente"}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/users", adminToken, gerBody); r.Code != http.StatusCreated {
		t.Fatalf("criar gerente: %d (%s)", r.Code, r.Body.String())
	}

	encToken := loginForToken(t, mux, "enc@test.local", "password123")
	gerToken := loginForToken(t, mux, "ger@test.local", "password123")
	scopeBlocked := []byte(`{"id":"rdo-scope-blocked","project_id":"proj-001","report_number":"RDO-SCOPE-BLOCKED","report_date":"2026-12-01","status":"draft","activities":[{"activity_id":"act-001","status":"in_progress"}]}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", encToken, scopeBlocked), http.StatusForbidden)
	var encID string
	if err := db.QueryRow(`SELECT id FROM users WHERE email = ?`, "enc@test.local").Scan(&encID); err != nil {
		t.Fatalf("consultar encarregado: %v", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`
		INSERT INTO workers (id,order_number,user_id,name,worker_type,status,created_at,updated_at)
		VALUES ('worker-enc','PES-9001',?,'Encarregado 1','internal','active',?,?)
	`, encID, now, now); err != nil {
		t.Fatalf("vincular worker ao encarregado: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO activity_assignments (id,activity_id,worker_id,assignment_role,start_date,created_at)
		VALUES ('aa-enc-rdo','act-001','worker-enc','executor','2026-12-01',?)
	`, now); err != nil {
		t.Fatalf("alocar worker à atividade do RDO: %v", err)
	}

	// 3. OS inexistente no RDO -> 400
	badWO := []byte(`{"id":"rdo-bad-wo","project_id":"proj-001","report_number":"RDO-BAD","report_date":"2026-12-01","status":"draft","weather_condition":"Ensolarado","work_orders":[{"work_order_id":"os-inexistente"}]}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", encToken, badWO), http.StatusBadRequest)

	// 4. Encarregado cria RDO relacional completo como rascunho
	rdoBody := []byte(`{
		"id":"rdo-rel-1",
		"project_id":"proj-001",
		"report_number":"RDO-REL-001",
		"report_date":"2026-12-01",
		"area":"Subestação Norte",
		"weather_condition":"Ensolarado",
		"shift_start":"07:00",
		"shift_end":"17:00",
		"machine_condition":"operational",
		"general_notes":"Turno produtivo",
		"status":"draft",
		"work_orders":[{"work_order_id":"os-001","notes":"Frente principal"}],
		"teams":[{"team_id":"team-001","workforce_mode":"aggregate","workers_count":6,"hours_worked":8.5}],
		"activities":[{"activity_id":"act-001","team_id":"team-001","actual_progress":80,"hours_worked":8,"status":"in_progress"}],
		"occurrences":[{"work_order_id":"os-001","title":"Chuva rápida","description":"Pausa de 20 minutos","occurrence_type":"clima","severity":"low"}],
		"checklist":{"template_id":"chk-tpl-safety-v1","answers":[{"checklist_item_id":"chk-item-1","answer":"compliant"},{"checklist_item_id":"chk-item-2","answer":"compliant"}]}
	}`)
	rCreate := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", encToken, rdoBody)
	if rCreate.Code != http.StatusCreated {
		t.Fatalf("criar RDO relacional: esperado 201, obtido %d (%s)", rCreate.Code, rCreate.Body.String())
	}

	// 5. GET /field-reports/{id} retorna todas as coleções hidratadas
	rGet := doJSONReq(mux, http.MethodGet, "/api/v1/field-reports/rdo-rel-1", gerToken, nil)
	if rGet.Code != http.StatusOK {
		t.Fatalf("GET /field-reports/{id}: esperado 200, obtido %d", rGet.Code)
	}
	var loaded models.FieldReport
	if err := json.Unmarshal(rGet.Body.Bytes(), &loaded); err != nil {
		t.Fatalf("decodificar RDO completo: %v", err)
	}
	if len(loaded.WorkOrders) != 1 || len(loaded.Teams) != 1 || len(loaded.Activities) != 1 || len(loaded.Occurrences) != 1 || loaded.Checklist == nil || len(loaded.Checklist.Answers) != 2 {
		t.Fatalf("relações incompletas no GET: wo=%d teams=%d act=%d occ=%d chk=%v",
			len(loaded.WorkOrders), len(loaded.Teams), len(loaded.Activities), len(loaded.Occurrences), loaded.Checklist)
	}

	// 6. Encarregado envia (draft -> submitted, v1 -> v2) e atualiza actual_progress da atividade para 80%
	submitBody := []byte(`{"status":"submitted","version":1}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", encToken, submitBody); r.Code != http.StatusOK {
		t.Fatalf("enviar RDO: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	rActs := doJSONReq(mux, http.MethodGet, "/api/v1/activities", gerToken, nil)
	var acts []models.Activity
	_ = json.Unmarshal(rActs.Body.Bytes(), &acts)
	if len(acts) == 0 || acts[0].ActualProgress != 80 {
		t.Fatalf("esperado actual_progress=80 na atividade após envio, obtido %+v", acts)
	}

	// 7. Encarregado NÃO pode aprovar (403)
	approveBody := []byte(`{"status":"approved","version":2}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", encToken, approveBody), http.StatusForbidden)

	// 8. Gerente rejeita (v2 -> v3), encarregado reenvia (v3 -> v4), gerente aprova (v4 -> v5) e fecha (v5 -> v6)
	rejectBody := []byte(`{"status":"rejected","version":2,"reason":"Faltou detalhar ocorrências"}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", gerToken, rejectBody); r.Code != http.StatusOK {
		t.Fatalf("gerente rejeitar: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	resubmitBody := []byte(`{"status":"submitted","version":3}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", encToken, resubmitBody); r.Code != http.StatusOK {
		t.Fatalf("encarregado reenviar: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	approveV4 := []byte(`{"status":"approved","version":4}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", gerToken, approveV4); r.Code != http.StatusOK {
		t.Fatalf("gerente aprovar: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	closeV5 := []byte(`{"status":"closed","version":5}`)
	if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", gerToken, closeV5); r.Code != http.StatusOK {
		t.Fatalf("gerente fechar: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}

	// 9. Após fechado, novas transições ou edições retornam 409
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports/rdo-rel-1/status", gerToken, []byte(`{"status":"draft","version":6}`)), http.StatusConflict)
}
