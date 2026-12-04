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

// ListActivities retorna todas as atividades não excluídas ordenadas por título.
func (r *Repository) ListActivities() ([]models.Activity, error) {
	rows, err := r.db.Query(activitySelect + ` WHERE deleted_at IS NULL ORDER BY title`)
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

// ListActivitiesByUser retorna atividades atribuídas ao usuário ou à sua OS.
func (r *Repository) ListActivitiesByUser(userID string) ([]models.Activity, error) {
	query := activitySelect + `
		WHERE deleted_at IS NULL AND (
			EXISTS (
				SELECT 1 FROM activity_assignments aa
				WHERE aa.activity_id = activities.id AND ` + workerAssignmentScope("aa") + `
			)
			OR EXISTS (
				SELECT 1 FROM work_order_assignments wa
				WHERE wa.work_order_id = activities.work_order_id
					AND ` + workerAssignmentScope("wa") + `
			)
		)
		ORDER BY title`
	args := append(workerAssignmentArgs(userID), workerAssignmentArgs(userID)...)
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
