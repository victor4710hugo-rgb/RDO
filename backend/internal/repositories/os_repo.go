package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const workOrderSelect = `
	SELECT
		id, project_id, unit_id, number, title, COALESCE(description, ''),
		priority, status, COALESCE(planned_start_date, ''), COALESCE(planned_end_date, ''),
		created_at, updated_at
	FROM work_orders
`

func scanWorkOrder(scanner interface{ Scan(...any) error }) (models.WorkOrder, error) {
	var o models.WorkOrder
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&o.ID, &o.ProjectID, &o.UnitID, &o.Number, &o.Title, &o.Description,
		&o.Priority, &o.Status, &o.PlannedStartDate, &o.PlannedEndDate,
		&createdAt, &updatedAt,
	); err != nil {
		return o, err
	}
	var err error
	if o.CreatedAt, err = parseTime(createdAt); err != nil {
		return o, err
	}
	if o.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return o, err
	}
	return o, nil
}

// ListWorkOrders retorna todas as OS não excluídas ordenadas por número (visão 360°).
func (r *Repository) ListWorkOrders() ([]models.WorkOrder, error) {
	return r.ListWorkOrdersByView("")
}

// ListWorkOrdersByView filtra todas as OS por visão (`""`, `"active"` ou `"history"`).
func (r *Repository) ListWorkOrdersByView(view string) ([]models.WorkOrder, error) {
	where := `WHERE deleted_at IS NULL`
	switch view {
	case "active":
		where += ` AND status NOT IN ('completed','cancelled')`
	case "history":
		where += ` AND status IN ('completed','cancelled')`
	}

	rows, err := r.db.Query(workOrderSelect + " " + where + ` ORDER BY number`)
	if err != nil {
		return nil, fmt.Errorf("listar OS: %w", err)
	}
	defer rows.Close()

	orders := make([]models.WorkOrder, 0)
	for rows.Next() {
		o, err := scanWorkOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("ler OS: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// ListWorkOrdersByUser retorna OS vigentes alocadas direta ou indiretamente ao usuário.
func (r *Repository) ListWorkOrdersByUser(userID string) ([]models.WorkOrder, error) {
	return r.ListWorkOrdersByUserAndView(userID, "")
}

// ListWorkOrdersByUserAndView aplica o filtro de escopo do trabalhador combinado com
// `active` (frentes em aberto dentro do prazo) ou `history` (OS concluídas ou prazos encerrados).
func (r *Repository) ListWorkOrdersByUserAndView(userID, view string) ([]models.WorkOrder, error) {
	var scopeClause string
	switch view {
	case "history":
		// Histórico imutável: OS concluídas/canceladas onde participou OU alocações cujo prazo já encerrou.
		scopeClause = `
			(
				work_orders.status IN ('completed','cancelled')
				AND (
					EXISTS (
						SELECT 1 FROM work_order_assignments wa
						WHERE wa.work_order_id = work_orders.id
							AND ` + workerAssignmentIdentityMatch("wa", "date('now')") + `
					)
					OR EXISTS (
						SELECT 1 FROM activities a
						JOIN activity_assignments aa ON aa.activity_id = a.id
						WHERE a.work_order_id = work_orders.id AND a.deleted_at IS NULL
							AND ` + workerAssignmentIdentityMatch("aa", "date('now')") + `
					)
				)
			)
			OR EXISTS (
				SELECT 1 FROM work_order_assignments wa
				WHERE wa.work_order_id = work_orders.id
					AND ` + workerAssignmentIdentityMatch("wa", "date('now')") + `
					AND wa.end_date IS NOT NULL AND wa.end_date < date('now')
			)
			OR EXISTS (
				SELECT 1 FROM activities a
				JOIN activity_assignments aa ON aa.activity_id = a.id
				WHERE a.work_order_id = work_orders.id AND a.deleted_at IS NULL
					AND ` + workerAssignmentIdentityMatch("aa", "date('now')") + `
					AND aa.end_date IS NOT NULL AND aa.end_date < date('now')
			)
		`
	default:
		statusFilter := ""
		if view == "active" {
			statusFilter = "AND work_orders.status NOT IN ('completed','cancelled') "
		}
		scopeClause = statusFilter + `(
			EXISTS (
				SELECT 1 FROM work_order_assignments wa
				WHERE wa.work_order_id = work_orders.id AND ` + workerAssignmentScope("wa") + `
			)
			OR EXISTS (
				SELECT 1
				FROM activities a
				JOIN activity_assignments aa ON aa.activity_id = a.id
				WHERE a.work_order_id = work_orders.id AND a.deleted_at IS NULL
					AND ` + workerAssignmentScope("aa") + `
			)
		)`
	}

	query := workOrderSelect + ` WHERE deleted_at IS NULL AND (` + scopeClause + `) ORDER BY number`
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
		return nil, fmt.Errorf("listar OS por trabalhador: %w", err)
	}
	defer rows.Close()

	orders := make([]models.WorkOrder, 0)
	for rows.Next() {
		o, err := scanWorkOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("ler OS: %w", err)
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// GetWorkOrderByID busca uma OS não excluída pelo identificador.
func (r *Repository) GetWorkOrderByID(id string) (models.WorkOrder, error) {
	o, err := scanWorkOrder(r.db.QueryRow(workOrderSelect+` WHERE id = ? AND deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrWorkOrderNotFound
	}
	return o, err
}
