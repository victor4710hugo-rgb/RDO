package repositories

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func nextWorkerOrderNumber(tx *sql.Tx) (string, error) {
	var maxSequence int
	if err := tx.QueryRow(`
		SELECT COALESCE(MAX(CAST(SUBSTR(order_number, 5) AS INTEGER)), 0)
		FROM workers WHERE order_number LIKE 'PES-%'
	`).Scan(&maxSequence); err != nil {
		return "", fmt.Errorf("calcular próximo número de ordem: %w", err)
	}
	return fmt.Sprintf("PES-%04d", maxSequence+1), nil
}

// CreateWorker cria uma pessoa sem conta de login e gera matrícula PES sequencial.
func (r *Repository) CreateWorker(actorID string, worker models.Worker) (models.Worker, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return worker, err
	}
	defer tx.Rollback()

	orderNumber, err := nextWorkerOrderNumber(tx)
	if err != nil {
		return worker, err
	}
	now, nowText := formatUTCNow()
	worker.ID = uuid.NewString()
	worker.OrderNumber = orderNumber
	worker.CreatedAt, worker.UpdatedAt = now, now
	if worker.Status == "" {
		worker.Status = "active"
	}
	if _, err := tx.Exec(`
		INSERT INTO workers (
			id, order_number, organization_id, client_id, user_id,
			name, document, job_title, worker_type, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, NULL, ?, ?, ?, ?, ?, ?, ?)
	`, worker.ID, worker.OrderNumber, worker.OrganizationID, worker.ClientID,
		worker.Name, nullableStr(worker.Document), nullableStr(worker.JobTitle),
		worker.WorkerType, worker.Status, nowText, nowText); err != nil {
		return worker, fmt.Errorf("inserir pessoa: %w", classifyReferenceWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "worker", worker.ID, "create", nil, worker, nowText); err != nil {
		return worker, err
	}
	if err := tx.Commit(); err != nil {
		return worker, err
	}
	return r.GetWorkerByID(worker.ID)
}

// UpdateWorker atualiza o cadastro preservando matrícula e vínculo com usuário.
func (r *Repository) UpdateWorker(actorID string, previous, next models.Worker) (models.Worker, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()

	_, nowText := formatUTCNow()
	result, err := tx.Exec(`
		UPDATE workers
		SET organization_id = ?, client_id = ?, name = ?, document = ?,
		    job_title = ?, worker_type = ?, status = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`, next.OrganizationID, next.ClientID, next.Name, nullableStr(next.Document),
		nullableStr(next.JobTitle), next.WorkerType, next.Status, nowText, next.ID)
	if err != nil {
		return next, fmt.Errorf("atualizar pessoa: %w", classifyReferenceWriteErr(err))
	}
	if count, err := result.RowsAffected(); err != nil {
		return next, fmt.Errorf("verificar atualização da pessoa: %w", err)
	} else if count == 0 {
		return next, ErrWorkerNotFound
	}
	if err := recordEntityAudit(tx, actorID, "worker", next.ID, "update", previous, next, nowText); err != nil {
		return next, err
	}
	if err := tx.Commit(); err != nil {
		return next, err
	}
	return r.GetWorkerByID(next.ID)
}

// DeleteWorker desativa a pessoa sem remover o histórico referenciado por RDOs e equipes.
func (r *Repository) DeleteWorker(actorID string, previous models.Worker) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, nowText := formatUTCNow()
	result, err := tx.Exec(`
		UPDATE workers
		SET deleted_at = ?, status = 'inactive', user_id = NULL, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`, nowText, nowText, previous.ID)
	if err != nil {
		return fmt.Errorf("excluir pessoa: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verificar exclusão da pessoa: %w", err)
	} else if count == 0 {
		return ErrWorkerNotFound
	}
	if err := recordEntityAudit(tx, actorID, "worker", previous.ID, "delete", previous, nil, nowText); err != nil {
		return err
	}
	return tx.Commit()
}
