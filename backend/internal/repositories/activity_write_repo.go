package repositories

import (
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// CreateActivity cria uma nova atividade vinculada a uma OS existente.
func (r *Repository) CreateActivity(actorID string, a models.Activity) (models.Activity, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	a.CreatedAt, a.UpdatedAt = now, now
	if _, err := tx.Exec(
		`INSERT INTO activities (
			id, work_order_id, title, description, priority, status,
			planned_progress, actual_progress, planned_start_date, planned_end_date,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.WorkOrderID, a.Title, nullableStr(a.Description), a.Priority, a.Status,
		a.PlannedProgress, a.ActualProgress, nullableStr(a.PlannedStartDate),
		nullableStr(a.PlannedEndDate), nowStr, nowStr,
	); err != nil {
		return a, fmt.Errorf("inserir atividade: %w", classifyOpWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "activity", a.ID, "create", nil, a, nowStr); err != nil {
		return a, err
	}
	if err := tx.Commit(); err != nil {
		return a, err
	}
	return r.GetActivityByID(a.ID)
}

// UpdateActivity atualiza uma atividade ativa.
func (r *Repository) UpdateActivity(actorID string, prev, next models.Activity) (models.Activity, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE activities SET
			work_order_id = ?, title = ?, description = ?, priority = ?, status = ?,
			planned_progress = ?, actual_progress = ?, planned_start_date = ?, planned_end_date = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		next.WorkOrderID, next.Title, nullableStr(next.Description), next.Priority, next.Status,
		next.PlannedProgress, next.ActualProgress, nullableStr(next.PlannedStartDate),
		nullableStr(next.PlannedEndDate), nowStr, next.ID,
	)
	if err != nil {
		return next, fmt.Errorf("atualizar atividade: %w", classifyOpWriteErr(err))
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return next, ErrActivityNotFound
	}
	if err := recordEntityAudit(tx, actorID, "activity", next.ID, "update", prev, next, nowStr); err != nil {
		return next, err
	}
	if err := tx.Commit(); err != nil {
		return next, err
	}
	return r.GetActivityByID(next.ID)
}

// DeleteActivity realiza soft delete preservando histórico de lançamentos em RDOs.
func (r *Repository) DeleteActivity(actorID string, prev models.Activity) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE activities SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		nowStr, nowStr, prev.ID,
	)
	if err != nil {
		return fmt.Errorf("excluir atividade: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrActivityNotFound
	}
	if err := recordEntityAudit(tx, actorID, "activity", prev.ID, "delete", prev, nil, nowStr); err != nil {
		return err
	}
	return tx.Commit()
}
