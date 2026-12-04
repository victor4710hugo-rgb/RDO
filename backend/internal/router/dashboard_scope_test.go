package router_test

import (
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

func TestDashboardUsesWorkerScopeForActiveAndHistory(t *testing.T) {
	_, db, repo, adminID, _, _ := setupTestRouterWithDB(t)
	role, err := services.NewRoleService(repo).Create(adminID, models.RoleInput{
		Name: "operador", Permissions: []string{"projects.read"},
	})
	if err != nil {
		t.Fatal(err)
	}
	user, err := services.NewUserService(repo).Create(models.CreateUserInput{
		Name: "Operador", Email: "dashboard-operator@test.local", Password: "password123", Role: role.Name,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	nowText := now.Format(time.RFC3339)
	statements := []string{
		`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('scope-client','Scope',?,?)`,
		`INSERT INTO projects (id,client_id,name,created_at,updated_at) VALUES ('scope-project','scope-client','Scope',?,?)`,
		`INSERT INTO work_orders (id,project_id,number,title,created_at,updated_at) VALUES ('scope-wo','scope-project','scope','Scope',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,status,created_at,updated_at) VALUES ('scope-active','scope-wo','Active','in_progress',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,status,created_at,updated_at) VALUES ('scope-done','scope-wo','Done','done',?,?)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement, nowText, nowText); err != nil {
			t.Fatal(err)
		}
	}
	worker, err := repo.CreateWorker(adminID, models.Worker{Name: "Pessoa", WorkerType: "internal"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.LinkWorkerUser(worker.ID, user.ID); err != nil {
		t.Fatal(err)
	}
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	for _, assignment := range []struct {
		id, activityID, startDate string
		endDate                   *string
	}{
		{id: "scope-aa-active", activityID: "scope-active", startDate: today},
		{id: "scope-aa-done", activityID: "scope-done", startDate: yesterday, endDate: &yesterday},
	} {
		if _, err := db.Exec(`
			INSERT INTO activity_assignments (
				id, activity_id, worker_id, assignment_role, start_date, end_date, created_at
			) VALUES (?, ?, ?, 'executor', ?, ?, ?)
		`, assignment.id, assignment.activityID, worker.ID, assignment.startDate, assignment.endDate, nowText); err != nil {
			t.Fatal(err)
		}
	}
	summary, err := repo.GetDashboardHealthRatios(user.ID, role.Name)
	if err != nil {
		t.Fatal(err)
	}
	if summary.MyScope.ActiveCount != 1 || summary.MyScope.CompletedHistoryCount != 1 {
		t.Fatalf("dashboard ignorou escopo de worker ativo/histórico: %+v", summary.MyScope)
	}
}
