package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// ============================================================================
// HELPERS INTERNOS DA TRANSAÇÃO DE ALOCAÇÃO
// ============================================================================

func assignmentTableInfo(targetType string) (table, fkCol string) {
	if targetType == "work_order" {
		return "work_order_assignments", "work_order_id"
	}
	return "activity_assignments", "activity_id"
}

func (r *Repository) findAssignmentByID(targetType, targetID, id string) (models.Assignment, error) {
	if targetType == "work_order" {
		items, err := r.ListWorkOrderAssignments(targetID)
		if err != nil {
			return models.Assignment{}, err
		}
		for _, it := range items {
			if it.ID == id {
				return it, nil
			}
		}
		return models.Assignment{}, ErrAssignmentNotFound
	}
	items, err := r.ListActivityAssignments(targetID)
	if err != nil {
		return models.Assignment{}, err
	}
	for _, it := range items {
		if it.ID == id {
			return it, nil
		}
	}
	return models.Assignment{}, ErrAssignmentNotFound
}

func validateAssignmentTargetTx(tx *sql.Tx, targetType, targetID string) error {
	var status string
	var err error
	if targetType == "work_order" {
		err = tx.QueryRow(`SELECT status FROM work_orders WHERE id = ? AND deleted_at IS NULL`, targetID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkOrderNotFound
		}
	} else {
		err = tx.QueryRow(`SELECT status FROM activities WHERE id = ? AND deleted_at IS NULL`, targetID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityNotFound
		}
	}
	if err != nil {
		return fmt.Errorf("consultar alvo da alocação: %w", err)
	}
	if status == "done" || status == "completed" || status == "cancelled" {
		return ErrTargetClosedForUpdates
	}
	return nil
}

func validateAssignmentAssigneeTx(tx *sql.Tx, workerID, teamID *string) error {
	if workerID != nil {
		var status string
		err := tx.QueryRow(`SELECT status FROM workers WHERE id = ? AND deleted_at IS NULL`, *workerID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkerNotFound
		}
		if err != nil {
			return fmt.Errorf("consultar pessoa da alocação: %w", err)
		}
		if status != "active" {
			return ErrWorkerNotFound
		}
	}
	if teamID != nil {
		var status string
		err := tx.QueryRow(`SELECT status FROM teams WHERE id = ?`, *teamID).Scan(&status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTeamNotFound
		}
		if err != nil {
			return fmt.Errorf("consultar equipe da alocação: %w", err)
		}
		if status != "active" {
			return ErrTeamNotFound
		}
	}
	return nil
}

func checkDuplicateActiveAssignmentTx(tx *sql.Tx, targetType, targetID string, in models.AssignmentInput) error {
	table, fkCol := assignmentTableInfo(targetType)
	col := "worker_id"
	val := ""
	if in.WorkerID != nil {
		val = *in.WorkerID
	} else if in.TeamID != nil {
		col = "team_id"
		val = *in.TeamID
	}

	var exists int
	q := fmt.Sprintf(`
		SELECT EXISTS (
			SELECT 1 FROM %s
			WHERE %s = ? AND %s = ? AND assignment_role = ?
				AND (end_date IS NULL OR end_date >= date('now'))
		)
	`, table, fkCol, col)
	if err := tx.QueryRow(q, targetID, val, in.AssignmentRole).Scan(&exists); err != nil {
		return fmt.Errorf("verificar alocação duplicada: %w", err)
	}
	if exists == 1 {
		return ErrDuplicateAssignment
	}
	return nil
}
