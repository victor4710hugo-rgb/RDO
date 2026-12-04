package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const workerSelect = `
	SELECT
		w.id, w.order_number,
		w.organization_id, COALESCE(o.name, ''),
		w.client_id, COALESCE(c.name, ''),
		w.user_id, COALESCE(u.email, ''), COALESCE(u.name, ''),
		w.name, COALESCE(w.document, ''), COALESCE(w.job_title, ''),
		w.worker_type, w.status, w.created_at, w.updated_at
	FROM workers w
	LEFT JOIN organizations o ON o.id = w.organization_id
	LEFT JOIN clients c ON c.id = w.client_id
	LEFT JOIN users u ON u.id = w.user_id AND u.deleted_at IS NULL
`

func scanWorker(scanner interface{ Scan(...any) error }) (models.Worker, error) {
	var worker models.Worker
	var orgID, clientID, userID sql.NullString
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&worker.ID, &worker.OrderNumber,
		&orgID, &worker.OrganizationName,
		&clientID, &worker.ClientName,
		&userID, &worker.LinkedUserEmail, &worker.LinkedUserName,
		&worker.Name, &worker.Document, &worker.JobTitle,
		&worker.WorkerType, &worker.Status, &createdAt, &updatedAt,
	); err != nil {
		return worker, err
	}
	if orgID.Valid {
		worker.OrganizationID = &orgID.String
	}
	if clientID.Valid {
		worker.ClientID = &clientID.String
	}
	if userID.Valid {
		worker.UserID = &userID.String
	}
	var err error
	if worker.CreatedAt, err = parseTime(createdAt); err != nil {
		return worker, err
	}
	if worker.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return worker, err
	}
	return worker, nil
}

// ListWorkers lista pessoas cadastradas com filtros opcionais.
func (r *Repository) ListWorkers(orgID, workerType, status string) ([]models.Worker, error) {
	query := workerSelect + ` WHERE w.deleted_at IS NULL`
	args := make([]any, 0, 3)
	if orgID != "" {
		query += ` AND w.organization_id = ?`
		args = append(args, orgID)
	}
	if workerType != "" {
		query += ` AND w.worker_type = ?`
		args = append(args, workerType)
	}
	if status != "" {
		query += ` AND w.status = ?`
		args = append(args, status)
	}
	rows, err := r.db.Query(query+` ORDER BY w.order_number ASC`, args...)
	if err != nil {
		return nil, fmt.Errorf("listar pessoas: %w", err)
	}
	defer rows.Close()

	items := make([]models.Worker, 0)
	for rows.Next() {
		worker, err := scanWorker(rows)
		if err != nil {
			return nil, fmt.Errorf("ler pessoa: %w", err)
		}
		items = append(items, worker)
	}
	return items, rows.Err()
}

// GetWorkerByID busca uma pessoa não excluída pelo UUID.
func (r *Repository) GetWorkerByID(id string) (models.Worker, error) {
	worker, err := scanWorker(r.db.QueryRow(workerSelect+` WHERE w.id = ? AND w.deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return worker, ErrWorkerNotFound
	}
	if err != nil {
		return worker, fmt.Errorf("consultar pessoa: %w", err)
	}
	return worker, nil
}
