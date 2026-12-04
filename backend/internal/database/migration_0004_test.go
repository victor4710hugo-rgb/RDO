package database

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// TestMigration0004PreservesLegacyAssignments verifica preservação de todos os tipos de alocação.
func TestMigration0004PreservesLegacyAssignments(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TEXT NOT NULL
		)
	`); err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:3] {
		if err := applyMigration(db, m); err != nil {
			t.Fatalf("migration %d: %v", m.version, err)
		}
	}

	seedLegacyAssignments(t, db)
	if err := applyMigration(db, migrations[3]); err != nil {
		t.Fatalf("migration 4: %v", err)
	}
	assertAssignment(t, db, "work_order_assignments", "wo-linked", "worker-1", "", "", "leader")
	assertAssignment(t, db, "work_order_assignments", "wo-legacy", "", "", "user-2", "executor")
	assertAssignment(t, db, "work_order_assignments", "wo-team", "", "team-1", "", "co_leader")
	assertAssignment(t, db, "activity_assignments", "act-linked", "worker-1", "", "", "leader")
	assertAssignment(t, db, "activity_assignments", "act-legacy", "", "", "user-2", "executor")
	assertAssignment(t, db, "activity_assignments", "act-team", "", "team-1", "", "inspector")

	var orderNumber string
	if err := db.QueryRow(`SELECT order_number FROM workers WHERE id = 'worker-1'`).Scan(&orderNumber); err != nil {
		t.Fatal(err)
	}
	if orderNumber != "PES-0001" {
		t.Fatalf("order_number = %q; want PES-0001", orderNumber)
	}
	for _, table := range []string{"team_members", "field_report_workers"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE worker_id = 'worker-1'`).Scan(&count); err != nil || count != 1 {
			t.Fatalf("%s worker references = %d; want 1 (err=%v)", table, count, err)
		}
	}
	foreignKeys, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	defer foreignKeys.Close()
	if foreignKeys.Next() {
		var table string
		var rowID sql.NullInt64
		var parent string
		var constraint int
		if err := foreignKeys.Scan(&table, &rowID, &parent, &constraint); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("foreign key violation after migration: %s row %v parent %s constraint %d", table, rowID, parent, constraint)
	}
	if err := foreignKeys.Err(); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("re-running migrations: %v", err)
	}
}

// seedLegacyAssignments cria os dados mínimos anteriores à v4 para validar a migração.
func seedLegacyAssignments(t *testing.T, db *sql.DB) {
	t.Helper()
	statements := []string{
		`INSERT INTO clients (id,name,created_at,updated_at) VALUES ('client-1','Client','now','now')`,
		`INSERT INTO users (id,name,email,created_at,updated_at) VALUES ('user-1','Linked','linked@test','now','now'),('user-2','Legacy','legacy@test','now','now')`,
		`INSERT INTO projects (id,client_id,name,created_at,updated_at) VALUES ('project-1','client-1','Project','now','now')`,
		`INSERT INTO work_orders (id,project_id,number,title,created_at,updated_at) VALUES ('wo-1','project-1','1','WO','now','now')`,
		`INSERT INTO activities (id,work_order_id,title,created_at,updated_at) VALUES ('act-1','wo-1','Activity','now','now')`,
		`INSERT INTO teams (id,name,team_type,created_at,updated_at) VALUES ('team-1','Team','internal','now','now')`,
		`INSERT INTO workers (id,user_id,name,worker_type,created_at,updated_at) VALUES ('worker-1','user-1','Worker','internal','now','now')`,
		`INSERT INTO team_members (id,team_id,worker_id,start_date,created_at) VALUES ('member-1','team-1','worker-1','2026-01-01','now')`,
		`INSERT INTO field_reports (id,project_id,report_number,report_date,created_at,updated_at) VALUES ('report-1','project-1','RDO-1','2026-01-01','now','now')`,
		`INSERT INTO field_report_teams (id,field_report_id,team_id,workforce_mode,created_at) VALUES ('report-team-1','report-1','team-1','individual','now')`,
		`INSERT INTO field_report_workers (id,field_report_id,field_report_team_id,worker_id,created_at) VALUES ('report-worker-1','report-1','report-team-1','worker-1','now')`,
		`INSERT INTO work_order_assignments (id,work_order_id,user_id,assignment_role,created_at) VALUES ('wo-linked','wo-1','user-1','lider','now'),('wo-legacy','wo-1','user-2',NULL,'now')`,
		`INSERT INTO work_order_assignments (id,work_order_id,team_id,assignment_role,created_at) VALUES ('wo-team','wo-1','team-1','colider','now')`,
		`INSERT INTO activity_assignments (id,activity_id,user_id,assignment_role,created_at) VALUES ('act-linked','act-1','user-1','leader','now'),('act-legacy','act-1','user-2',NULL,'now')`,
		`INSERT INTO activity_assignments (id,activity_id,team_id,assignment_role,created_at) VALUES ('act-team','act-1','team-1','fiscal','now')`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("seeding legacy data: %v", err)
		}
	}
}

// assertAssignment verifica referências migradas e papéis normalizados na tabela informada.
func assertAssignment(t *testing.T, db *sql.DB, table, id, workerID, teamID, userID, role string) {
	t.Helper()
	query := `SELECT COALESCE(worker_id,''), COALESCE(team_id,''), COALESCE(user_id,''), assignment_role FROM ` + table + ` WHERE id = ?`
	var gotWorker, gotTeam, gotUser, gotRole string
	if err := db.QueryRow(query, id).Scan(&gotWorker, &gotTeam, &gotUser, &gotRole); err != nil {
		t.Fatalf("%s %s: %v", table, id, err)
	}
	if gotWorker != workerID || gotTeam != teamID || gotUser != userID || gotRole != role {
		t.Fatalf("%s %s = (%q,%q,%q,%q); want (%q,%q,%q,%q)",
			table, id, gotWorker, gotTeam, gotUser, gotRole, workerID, teamID, userID, role)
	}
}
