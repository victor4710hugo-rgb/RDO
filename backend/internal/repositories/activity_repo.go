package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const activitySelect = `
	SELECT
		id, work_order_id, title, COALESCE(description, ''),
		priority, status, planned_progress, actual_progress,
		COALESCE(planned_start_date, ''), COALESCE(planned_end_date, ''),
		created_at, updated_at
	FROM activities
`

func scanActivity(scanner interface{ Scan(...any) error }) (models.Activity, error) {
	var a models.Activity
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&a.ID, &a.WorkOrderID, &a.Title, &a.Description,
		&a.Priority, &a.Status, &a.PlannedProgress, &a.ActualProgress,
		&a.PlannedStartDate, &a.PlannedEndDate, &createdAt, &updatedAt,
	); err != nil {
		return a, err
	}
	var err error
	if a.CreatedAt, err = parseTime(createdAt); err != nil {
		return a, err
	}
	if a.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return a, err
	}
	return a, nil
}

// ListActivities retorna todas as atividades não excluídas ordenadas por título (visão 360°).
func (r *Repository) ListActivities() ([]models.Activity, error) {
	return r.ListActivitiesByView("")
}

// ListActivitiesByView filtra todas as atividades por visão (`""`, `"active"` ou `"history"`).
func (r *Repository) ListActivitiesByView(view string) ([]models.Activity, error) {
	where := `WHERE deleted_at IS NULL`
	switch view {
	case "active":
		where += ` AND status NOT IN ('done','cancelled')`
	case "history":
		where += ` AND status IN ('done','cancelled')`
	}

	rows, err := r.db.Query(activitySelect + " " + where + ` ORDER BY title`)
	if err != nil {
		return nil, fmt.Errorf("listar atividades: %w", err)
	}
	defer rows.Close()

	activities := make([]models.Activity, 0)
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, fmt.Errorf("ler atividade: %w", err)
		}
		activities = append(activities, a)
	}
	return activities, rows.Err()
}

// ListActivitiesByUser retorna atividades vigentes no escopo do trabalhador.
func (r *Repository) ListActivitiesByUser(userID string) ([]models.Activity, error) {
	return r.ListActivitiesByUserAndView(userID, "")
}

// ListActivitiesByUserAndView aplica a regra de necessidade de saber:
// - Empregado de linha (`executor`): enxerga apenas atividades onde está inserido.
// - Líder / Colíder de OS (`leader`, `co_leader`): enxerga todas as atividades da OS liderada.
// - Visão `history`: preserva atividades concluídas (`done`/`cancelled`) e períodos encerrados.
func (r *Repository) ListActivitiesByUserAndView(userID, view string) ([]models.Activity, error) {
	var scopeClause string
	switch view {
	case "history":
		scopeClause = `
			(
				activities.status IN ('done','cancelled')
				AND (
					EXISTS (
						SELECT 1 FROM activity_assignments aa
						WHERE aa.activity_id = activities.id
							AND ` + workerAssignmentIdentityMatch("aa", "date('now')") + `
					)
					OR EXISTS (
						SELECT 1 FROM work_order_assignments wa
						WHERE wa.work_order_id = activities.work_order_id
							AND wa.assignment_role IN ('leader','co_leader')
							AND ` + workerAssignmentIdentityMatch("wa", "date('now')") + `
					)
				)
			)
			OR EXISTS (
				SELECT 1 FROM activity_assignments aa
				WHERE aa.activity_id = activities.id
					AND ` + workerAssignmentIdentityMatch("aa", "date('now')") + `
					AND aa.end_date IS NOT NULL AND aa.end_date < date('now')
			)
			OR EXISTS (
				SELECT 1 FROM work_order_assignments wa
				WHERE wa.work_order_id = activities.work_order_id
					AND wa.assignment_role IN ('leader','co_leader')
					AND ` + workerAssignmentIdentityMatch("wa", "date('now')") + `
					AND wa.end_date IS NOT NULL AND wa.end_date < date('now')
			)
		`
	default:
		statusFilter := ""
		if view == "active" {
			statusFilter = "AND activities.status NOT IN ('done','cancelled') "
		}
		scopeClause = statusFilter + `(
			EXISTS (
				SELECT 1 FROM activity_assignments aa
				WHERE aa.activity_id = activities.id AND ` + workerAssignmentScope("aa") + `
			)
			OR EXISTS (
				SELECT 1 FROM work_order_assignments wa
				WHERE wa.work_order_id = activities.work_order_id
					AND wa.assignment_role IN ('leader','co_leader')
					AND ` + workerAssignmentScope("wa") + `
			)
		)`
	}

	query := activitySelect + ` WHERE deleted_at IS NULL AND (` + scopeClause + `) ORDER BY title`
	var args []any
	if view == "history" {
		for range 4 {
			args = append(args, workerAssignmentArgs(userID)...)
		}
	} else {
		args = append(workerAssignmentArgs(userID), workerAssignmentArgs(userID)...)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar atividades por trabalhador: %w", err)
	}
	defer rows.Close()

	activities := make([]models.Activity, 0)
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, fmt.Errorf("ler atividade: %w", err)
		}
		activities = append(activities, a)
	}
	return activities, rows.Err()
}

// GetActivityByID busca uma atividade não excluída pelo identificador.
func (r *Repository) GetActivityByID(id string) (models.Activity, error) {
	a, err := scanActivity(r.db.QueryRow(activitySelect+` WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrActivityNotFound
	}
	return a, err
}
