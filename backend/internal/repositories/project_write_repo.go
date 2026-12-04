package repositories

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func classifyOpWriteErr(err error) error {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unique"):
		return ErrWorkOrderNumberExists
	default:
		return classifyReferenceWriteErr(err)
	}
}

func classifyReferenceWriteErr(err error) error {
	if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
		return ErrInvalidOperationRef
	}
	return err
}

func isUniqueConstraintError(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}

func recordEntityAudit(tx *sql.Tx, actorID, entityType, entityID, action string, oldVal, newVal any, nowStr string) error {
	var oldJSON, newJSON *string
	if oldVal != nil {
		if b, err := json.Marshal(oldVal); err == nil {
			s := string(b)
			oldJSON = &s
		}
	}
	if newVal != nil {
		if b, err := json.Marshal(newVal); err == nil {
			s := string(b)
			newJSON = &s
		}
	}
	_, err := tx.Exec(
		`INSERT INTO audit_logs (id, user_id, entity_type, entity_id, action, old_values, new_values, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), nullableStr(actorID), entityType, entityID, action, oldJSON, newJSON, nowStr,
	)
	return err
}

// CreateClient cadastra um novo cliente ativo.
func (r *Repository) CreateClient(actorID string, c models.Client) (models.Client, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return c, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	c.Status = "active"
	c.CreatedAt, c.UpdatedAt = now, now
	if _, err := tx.Exec(
		`INSERT INTO clients (id, name, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.Status, nowStr, nowStr,
	); err != nil {
		return c, fmt.Errorf("inserir cliente: %w", err)
	}
	if err := recordEntityAudit(tx, actorID, "client", c.ID, "create", nil, c, nowStr); err != nil {
		return c, err
	}
	return c, tx.Commit()
}

// CreateProject cria um novo projeto vinculado a um cliente existente.
func (r *Repository) CreateProject(actorID string, p models.Project) (models.Project, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return p, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	p.CreatedAt, p.UpdatedAt = now, now
	if _, err := tx.Exec(
		`INSERT INTO projects (
			id, client_id, name, description, start_date, end_date,
			workforce_control_mode, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.ClientID, p.Name, nullableStr(p.Description), nullableStr(p.StartDate),
		nullableStr(p.EndDate), p.WorkforceControlMode, p.Status, nowStr, nowStr,
	); err != nil {
		return p, fmt.Errorf("inserir projeto: %w", classifyOpWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "project", p.ID, "create", nil, p, nowStr); err != nil {
		return p, err
	}
	if err := tx.Commit(); err != nil {
		return p, err
	}
	return r.GetProjectByID(p.ID)
}

// UpdateProject atualiza os dados de um projeto ativo.
func (r *Repository) UpdateProject(actorID string, prev, next models.Project) (models.Project, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE projects SET
			client_id = ?, name = ?, description = ?, start_date = ?, end_date = ?,
			workforce_control_mode = ?, status = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		next.ClientID, next.Name, nullableStr(next.Description), nullableStr(next.StartDate),
		nullableStr(next.EndDate), next.WorkforceControlMode, next.Status, nowStr, next.ID,
	)
	if err != nil {
		return next, fmt.Errorf("atualizar projeto: %w", classifyOpWriteErr(err))
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return next, ErrProjectNotFound
	}
	if err := recordEntityAudit(tx, actorID, "project", next.ID, "update", prev, next, nowStr); err != nil {
		return next, err
	}
	if err := tx.Commit(); err != nil {
		return next, err
	}
	return r.GetProjectByID(next.ID)
}

// DeleteProject realiza exclusão lógica (soft delete) preservando histórico de RDOs.
func (r *Repository) DeleteProject(actorID string, prev models.Project) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, nowStr := formatUTCNow()
	res, err := tx.Exec(
		`UPDATE projects SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		nowStr, nowStr, prev.ID,
	)
	if err != nil {
		return fmt.Errorf("excluir projeto: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrProjectNotFound
	}
	if err := recordEntityAudit(tx, actorID, "project", prev.ID, "delete", prev, nil, nowStr); err != nil {
		return err
	}
	return tx.Commit()
}
