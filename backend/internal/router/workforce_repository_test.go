package router_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/database"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

func TestWorkerRepositorySequentialIDsLinkUpdateAndDelete(t *testing.T) {
	_, _, repo, actorID, _, _ := setupTestRouterWithDB(t)
	const count = 6
	results := make(chan models.Worker, count)
	errs := make(chan error, count)
	var wg sync.WaitGroup
	for range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker, err := repo.CreateWorker(actorID, models.Worker{
				Name: "Operador", WorkerType: "internal", Status: "active",
			})
			if err != nil {
				errs <- err
				return
			}
			results <- worker
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	numbers := make(map[string]bool, count)
	var selected models.Worker
	for worker := range results {
		numbers[worker.OrderNumber] = true
		selected = worker
	}
	for i := 1; i <= count; i++ {
		if number := fmt.Sprintf("PES-%04d", i); !numbers[number] {
			t.Fatalf("matrícula %s ausente na criação concorrente", number)
		}
	}

	if err := repo.LinkWorkerUser(selected.ID, actorID); err != nil {
		t.Fatal(err)
	}
	previous, err := repo.GetWorkerByID(selected.ID)
	if err != nil {
		t.Fatal(err)
	}
	next := previous
	next.Name = "Operador atualizado"
	updated, err := repo.UpdateWorker(actorID, previous, next)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != next.Name || updated.OrderNumber != previous.OrderNumber ||
		updated.UserID == nil || *updated.UserID != actorID {
		t.Fatalf("atualização alterou campos preservados: %+v", updated)
	}
	if err := repo.DeleteWorker(actorID, updated); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetWorkerByID(selected.ID); !errors.Is(err, repositories.ErrWorkerNotFound) {
		t.Fatalf("worker excluído logicamente deve ficar indisponível: %v", err)
	}
}

func TestReportScopeChecksActivityProjectForGlobalActors(t *testing.T) {
	_, db, repo, adminID, _, _ := setupTestRouterWithDB(t)
	if err := database.Seed(db); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, query := range []string{
		`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('client-scope','Scope',?,?)`,
		`INSERT INTO projects (id,client_id,name,created_at,updated_at) VALUES ('project-scope','client-scope','Scope',?,?)`,
		`INSERT INTO work_orders (id,project_id,number,title,created_at,updated_at) VALUES ('wo-scope','project-scope','scope','Scope',?,?)`,
		`INSERT INTO activities (id,work_order_id,title,created_at,updated_at) VALUES ('activity-scope','wo-scope','Scope',?,?)`,
	} {
		if _, err := db.Exec(query, now, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.ValidateWorkerReportScope(adminID, "proj-001", "2026-01-01", []string{"activity-scope"}); !errors.Is(err, repositories.ErrActivityProjectMismatch) {
		t.Fatalf("atividade de outro projeto: esperado mismatch, obtido %v", err)
	}
	if err := repo.ValidateWorkerReportScope(adminID, "project-scope", "2026-01-01", []string{"missing-activity"}); !errors.Is(err, repositories.ErrActivityNotFound) {
		t.Fatalf("atividade inexistente: esperado not found, obtido %v", err)
	}
	if err := repo.ValidateWorkerReportScope(adminID, "project-scope", "2026-01-01", []string{"activity-scope"}); err != nil {
		t.Fatalf("atividade válida em projeto correspondente: %v", err)
	}
}

func TestWorkOrderHistoryIncludesExpiredActivityAssignment(t *testing.T) {
	_, db, repo, adminID, _, _ := setupTestRouterWithDB(t)
	if err := database.Seed(db); err != nil {
		t.Fatal(err)
	}
	var userID string
	if err := db.QueryRow(`SELECT id FROM users WHERE email = 'gerente@test.local'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	worker, err := repo.CreateWorker(adminID, models.Worker{Name: "Histórico", WorkerType: "internal"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.LinkWorkerUser(worker.ID, userID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := db.Exec(`
		INSERT INTO activity_assignments (
			id, activity_id, worker_id, assignment_role, start_date, end_date, created_at
		) VALUES ('expired-activity-assignment','act-001',?,'executor',?,?,?)
	`, worker.ID, now.AddDate(0, 0, -5).Format("2006-01-02"),
		now.AddDate(0, 0, -1).Format("2006-01-02"), now.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	orders, err := repo.ListWorkOrdersByUserAndView(userID, "history")
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range orders {
		if order.ID == "os-001" {
			return
		}
	}
	t.Fatal("histórico não incluiu OS com alocação encerrada somente na atividade")
}

func TestDashboardRatiosAndGlobalScopeCounts(t *testing.T) {
	_, db, repo, adminID, _, _ := setupTestRouterWithDB(t)
	now := time.Now().UTC()
	nowText := now.Format(time.RFC3339)
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
	statements := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('dash-client','Dashboard',?,?)`, []any{nowText, nowText}},
		{`INSERT INTO projects (id,client_id,name,end_date,status,created_at,updated_at) VALUES ('dash-project','dash-client','Dashboard',?,'in_progress',?,?)`, []any{yesterday, nowText, nowText}},
		{`INSERT INTO work_orders (id,project_id,number,title,status,planned_end_date,created_at,updated_at) VALUES ('dash-wo','dash-project','dash','Dashboard','in_progress',?,?,?)`, []any{yesterday, nowText, nowText}},
		{`INSERT INTO activities (id,work_order_id,title,status,planned_progress,actual_progress,planned_end_date,created_at,updated_at) VALUES ('dash-delayed','dash-wo','Delayed','in_progress',50,50,?,?,?)`, []any{yesterday, nowText, nowText}},
		{`INSERT INTO activities (id,work_order_id,title,status,planned_progress,actual_progress,planned_end_date,created_at,updated_at) VALUES ('dash-blocked','dash-wo','Blocked','blocked',50,50,?,?,?)`, []any{tomorrow, nowText, nowText}},
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement.query, statement.args...); err != nil {
			t.Fatal(err)
		}
	}
	ratios, err := repo.GetDashboardHealthRatios(adminID, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if ratios.Projects.DelayedPct != 100 || ratios.WorkOrders.DelayedPct != 100 ||
		ratios.Activities.DelayedPct != 50 || ratios.Activities.BlockedPct != 50 {
		t.Fatalf("percentuais incorretos: %+v", ratios)
	}
	if ratios.MyScope.ActiveCount != 2 || ratios.MyScope.DelayedCount != 1 {
		t.Fatalf("contadores globais incorretos: %+v", ratios.MyScope)
	}
}
