package repositories

import (
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// CreateWorkOrder cria uma nova ordem de serviço validando FK e unicidade por projeto.
func (r *Repository) CreateWorkOrder(actorID string, o models.WorkOrder) (models.WorkOrder, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return o, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	o.CreatedAt, o.UpdatedAt = now, now
	if _, err := tx.Exec(
		`INSERT INTO work_orders (
			id, project_id, unit_id, number, title, description,
			priority, status, planned_start_date, planned_end_date, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.ID, o.ProjectID, o.UnitID, o.Number, o.Title, nullableStr(o.Description),
		o.Priority, o.Status, nullableStr(o.PlannedStartDate), nullableStr(o.PlannedEndDate),
		nowStr, nowStr,
	); err != nil {
		return o, fmt.Errorf("inserir OS: %w", classifyOpWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "work_order", o.ID, "create", nil, o, nowStr); err != nil {
		return o, err
	}
	if err := tx.Commit(); err != nil {
		return o, err
	}
	return r.GetWorkOrderByID(o.ID)
}

// UpdateWorkOrder atualiza uma OS ativa.
func (r *Repository) UpdateWorkOrder(actorID string, prev, next models.WorkOrder) (models.WorkOrder, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE work_orders SET
			project_id = ?, unit_id = ?, number = ?, title = ?, description = ?,
			priority = ?, status = ?, planned_start_date = ?, planned_end_date = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		next.ProjectID, next.UnitID, next.Number, next.Title, nullableStr(next.Description),
		next.Priority, next.Status, nullableStr(next.PlannedStartDate), nullableStr(next.PlannedEndDate),
		nowStr, next.ID,
	)
	if err != nil {
		return next, fmt.Errorf("atualizar OS: %w", classifyOpWriteErr(err))
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return next, ErrWorkOrderNotFound
	}
	if err := recordEntityAudit(tx, actorID, "work_order", next.ID, "update", prev, next, nowStr); err != nil {
		return next, err
	}
	if err := tx.Commit(); err != nil {
		return next, err
	}
	return r.GetWorkOrderByID(next.ID)
}

// DeleteWorkOrder realiza soft delete preservando vínculos históricos em RDOs.
func (r *Repository) DeleteWorkOrder(actorID string, prev models.WorkOrder) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE work_orders SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		nowStr, nowStr, prev.ID,
	)
	if err != nil {
		return fmt.Errorf("excluir OS: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrWorkOrderNotFound
	}
	if err := recordEntityAudit(tx, actorID, "work_order", prev.ID, "delete", prev, nil, nowStr); err != nil {
		return err
	}
	return tx.Commit()
}
