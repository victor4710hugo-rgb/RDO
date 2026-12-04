package router_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/database"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// TestOperationalWorkerScope valida escopo global, contas sem vínculo e alocações por equipe.
func TestOperationalWorkerScope(t *testing.T) {
	mux, db, repo, adminID, adminToken, managerToken := setupTestRouterWithDB(t)
	if err := database.Seed(db); err != nil {
		t.Fatal(err)
	}
	insertScopeFixtures(t, db)

	role, err := services.NewRoleService(repo).Create(adminID, models.RoleInput{
		Name:        "operador",
		Permissions: []string{"projects.read", "work_orders.read", "activities.read", "sync.pull"},
	})
	if err != nil {
		t.Fatal(err)
	}
	operator, err := services.NewUserService(repo).Create(models.CreateUserInput{
		Name: "Operador", Email: "operator@test.local", Password: "password123", Role: role.Name,
	})
	if err != nil {
		t.Fatal(err)
	}
	var workers int
	if err := db.QueryRow(`SELECT COUNT(*) FROM workers`).Scan(&workers); err != nil || workers != 0 {
		t.Fatalf("criar usuário não deve criar worker: count=%d err=%v", workers, err)
	}
	operatorToken := loginForToken(t, mux, operator.Email, "password123")

	for _, path := range []string{"/api/v1/projects", "/api/v1/work-orders", "/api/v1/activities"} {
		assertEmptyIDs(t, doJSONReq(mux, http.MethodGet, path, operatorToken, nil))
	}
	for _, token := range []string{managerToken, adminToken} {
		assertListIDs(t, mux, "/api/v1/projects", token, []string{"proj-001", "project-2", "project-3"})
		assertListIDs(t, mux, "/api/v1/work-orders", token, []string{"os-001", "wo-2", "wo-3"})
		assertListIDs(t, mux, "/api/v1/activities", token, []string{"act-001", "act-active", "act-expired", "act-unassigned"})
	}
	var unlinkedPull models.SyncPullResponse
	unlinkedRec := doJSONReq(mux, http.MethodGet, "/api/v1/sync/pull", operatorToken, nil)
	if unlinkedRec.Code != http.StatusOK || json.Unmarshal(unlinkedRec.Body.Bytes(), &unlinkedPull) != nil ||
		len(unlinkedPull.Projects) != 0 || len(unlinkedPull.WorkOrders) != 0 || len(unlinkedPull.Activities) != 0 {
		t.Fatalf("sync de usuário sem vínculo deve ter listas operacionais vazias: %d (%s)", unlinkedRec.Code, unlinkedRec.Body.String())
	}

	now := time.Now().UTC()
	nowDate := now.Format("2006-01-02")
	if _, err := db.Exec(`
		INSERT INTO workers (id,order_number,name,worker_type,status,created_at,updated_at)
		VALUES ('worker-operator','PES-9001','Operador','internal','active',?,?),
		       ('worker-other','PES-9002','Outro','internal','active',?,?)
	`, now.Format(time.RFC3339), now.Format(time.RFC3339), now.Format(time.RFC3339), now.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	assertJSONError(t, doJSONReq(mux, http.MethodPatch, "/api/v1/workers/worker-operator/user-link", operatorToken,
		[]byte(`{"user_id":"`+operator.ID+`"}`)), http.StatusForbidden)
	if rec := doJSONReq(mux, http.MethodPatch, "/api/v1/workers/worker-operator/user-link", adminToken,
		[]byte(`{"user_id":"`+operator.ID+`"}`)); rec.Code != http.StatusOK {
		t.Fatalf("vínculo explícito: esperado 200, obtido %d (%s)", rec.Code, rec.Body.String())
	}
	assertJSONError(t, doJSONReq(mux, http.MethodPatch, "/api/v1/workers/worker-other/user-link", adminToken,
		[]byte(`{"user_id":"`+operator.ID+`"}`)), http.StatusConflict)

	insertAssignments(t, db, nowDate, now.AddDate(0, 0, -2).Format("2006-01-02"), now.AddDate(0, 0, -1).Format("2006-01-02"))
	for path, ids := range map[string][]string{
		"/api/v1/projects":    {"proj-001", "project-2"},
		"/api/v1/work-orders": {"os-001", "wo-2"},
		"/api/v1/activities":  {"act-001", "act-active"},
	} {
		assertListIDs(t, mux, path, operatorToken, ids)
	}

	var syncResp models.SyncPullResponse
	rec := doJSONReq(mux, http.MethodGet, "/api/v1/sync/pull", operatorToken, nil)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &syncResp) != nil {
		t.Fatalf("sync scoped retornou %d: %s", rec.Code, rec.Body.String())
	}
	if len(syncResp.Projects) != 2 || len(syncResp.WorkOrders) != 2 || len(syncResp.Activities) != 2 {
		t.Fatalf("sync ignorou escopo de worker: projects=%d work_orders=%d activities=%d",
			len(syncResp.Projects), len(syncResp.WorkOrders), len(syncResp.Activities))
	}
}

// insertScopeFixtures cria projetos e operações além do projeto incluído no seed.
func insertScopeFixtures(t *testing.T, db *sql.DB) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	statements := []string{
		`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('client-2','Client 2',?,?)`,
		`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('client-3','Client 3',?,?)`,
		`INSERT INTO projects (id,client_id,name,created_at,updated_at) VALUES ('project-2','client-2','Project 2',?,?)`,
		`INSERT INTO projects (id,client_id,name,created_at,updated_at) VALUES ('project-3','client-3','Project 3',?,?)`,
		`INSERT INTO work_orders (id,project_id,number,title,created_at,updated_at) VALUES ('wo-2','project-2','2','WO 2',?,?)`,
		`INSERT INTO work_orders (id,project_id,number,title,created_at,updated_at) VALUES ('wo-3','project-3','3','WO 3',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,created_at,updated_at) VALUES ('act-active','wo-2','Active',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,created_at,updated_at) VALUES ('act-expired','wo-2','Expired',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,created_at,updated_at) VALUES ('act-unassigned','wo-3','Unassigned',?,?)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement, now, now); err != nil {
			t.Fatalf("inserir fixtures operacionais: %v", err)
		}
	}
}

// insertAssignments cria alocações diretas/por equipe ativas e expiradas para os testes.
func insertAssignments(t *testing.T, db *sql.DB, today, oldDate, expiredDate string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO work_order_assignments (id,work_order_id,worker_id,created_at) VALUES ('wa-direct','os-001','worker-operator',?)`, []any{now}},
		{`INSERT INTO teams (id,name,team_type,created_at,updated_at) VALUES ('team-active','Active','internal',?,?)`, []any{now, now}},
		{`INSERT INTO teams (id,name,team_type,created_at,updated_at) VALUES ('team-expired','Expired','internal',?,?)`, []any{now, now}},
		{`INSERT INTO team_members (id,team_id,worker_id,start_date,created_at) VALUES ('member-active','team-active','worker-operator',?,?)`, []any{today, now}},
		{`INSERT INTO team_members (id,team_id,worker_id,start_date,end_date,created_at) VALUES ('member-expired','team-expired','worker-operator',?,?,?)`, []any{oldDate, expiredDate, now}},
		{`INSERT INTO activity_assignments (id,activity_id,team_id,created_at) VALUES ('aa-active','act-active','team-active',?)`, []any{now}},
		{`INSERT INTO activity_assignments (id,activity_id,team_id,created_at) VALUES ('aa-expired','act-expired','team-expired',?)`, []any{now}},
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement.query, statement.args...); err != nil {
			t.Fatalf("inserir alocações: %v", err)
		}
	}
}

// assertEmptyIDs exige resposta 200 com lista JSON vazia.
func assertEmptyIDs(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	var items []struct {
		ID string `json:"id"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &items) != nil || len(items) != 0 {
		t.Fatalf("esperado 200 com [], obtido %d (%s)", rec.Code, rec.Body.String())
	}
}

// assertListIDs compara os identificadores retornados com os esperados para o escopo.
func assertListIDs(t *testing.T, mux *http.ServeMux, path, token string, want []string) {
	t.Helper()
	rec := doJSONReq(mux, http.MethodGet, path, token, nil)
	var items []struct {
		ID string `json:"id"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &items) != nil {
		t.Fatalf("GET %s retornou %d: %s", path, rec.Code, rec.Body.String())
	}
	got := make(map[string]bool, len(items))
	for _, item := range items {
		got[item.ID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("GET %s: IDs = %v; esperava %v", path, got, want)
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("GET %s: ID %q ausente em %v", path, id, got)
		}
	}
}
