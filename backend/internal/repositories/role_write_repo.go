package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func replaceRolePermissions(tx *sql.Tx, roleID string, codes []string) error {
	if _, err := tx.Exec(`DELETE FROM role_permissions WHERE role_id = ?`, roleID); err != nil {
		return fmt.Errorf("limpar permissões do papel: %w", err)
	}
	for _, code := range codes {
		var permID string
		err := tx.QueryRow(`SELECT id FROM permissions WHERE code = ?`, code).Scan(&permID)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrUnknownPermission, code)
		}
		if err != nil {
			return fmt.Errorf("consultar permissão %s: %w", code, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)`,
			roleID, permID,
		); err != nil {
			return fmt.Errorf("vincular permissão %s: %w", code, err)
		}
	}
	return nil
}

func recordRoleAudit(tx *sql.Tx, actorID, roleID, action string, oldVal, newVal any, nowStr string) error {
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
	var userID any
	if strings.TrimSpace(actorID) != "" {
		userID = actorID
	}
	_, err := tx.Exec(
		`INSERT INTO audit_logs (id, user_id, entity_type, entity_id, action, old_values, new_values, created_at)
		 VALUES (?, ?, 'role', ?, ?, ?, ?, ?)`,
		uuid.NewString(), userID, roleID, action, oldJSON, newJSON, nowStr,
	)
	if err != nil {
		return fmt.Errorf("registrar auditoria do papel: %w", err)
	}
	return nil
}

// CreateRole cria um novo papel, vincula suas permissões e registra auditoria em transação.
func (r *Repository) CreateRole(actorID string, role models.Role) (models.Role, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return role, err
	}
	defer tx.Rollback()

	var dup int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM roles WHERE LOWER(name) = LOWER(?)`, role.Name).Scan(&dup); err != nil {
		return role, err
	}
	if dup > 0 {
		return role, ErrRoleNameExists
	}

	now, nowStr := formatUTCNow()
	role.CreatedAt = now
	if _, err := tx.Exec(
		`INSERT INTO roles (id, name, description, created_at) VALUES (?, ?, ?, ?)`,
		role.ID, role.Name, role.Description, nowStr,
	); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return role, ErrRoleNameExists
		}
		return role, fmt.Errorf("inserir papel: %w", err)
	}

	if err := replaceRolePermissions(tx, role.ID, role.Permissions); err != nil {
		return role, err
	}
	if err := recordRoleAudit(tx, actorID, role.ID, "create", nil, role, nowStr); err != nil {
		return role, err
	}
	return role, tx.Commit()
}

// UpdateRole atualiza nome, descrição e permissões de um papel em transação com auditoria.
func (r *Repository) UpdateRole(actorID string, prev, next models.Role) (models.Role, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return next, err
	}
	defer tx.Rollback()

	var dup int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM roles WHERE LOWER(name) = LOWER(?) AND id <> ?`,
		next.Name, next.ID,
	).Scan(&dup); err != nil {
		return next, err
	}
	if dup > 0 {
		return next, ErrRoleNameExists
	}

	res, err := tx.Exec(
		`UPDATE roles SET name = ?, description = ? WHERE id = ?`,
		next.Name, next.Description, next.ID,
	)
	if err != nil {
		return next, fmt.Errorf("atualizar papel: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return next, ErrRoleNotFound
	}

	if err := replaceRolePermissions(tx, next.ID, next.Permissions); err != nil {
		return next, err
	}

	_, nowStr := formatUTCNow()
	if err := recordRoleAudit(tx, actorID, next.ID, "update", prev, next, nowStr); err != nil {
		return next, err
	}
	next.CreatedAt = prev.CreatedAt
	next.UsersCount = prev.UsersCount
	return next, tx.Commit()
}

// DeleteRole exclui um papel se não houver usuários ativos vinculados e registra auditoria.
func (r *Repository) DeleteRole(actorID string, prev models.Role) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var activeUsers int
	if err := tx.QueryRow(`
		SELECT COUNT(*)
		FROM user_roles ur
		JOIN users u ON u.id = ur.user_id
		WHERE ur.role_id = ? AND u.deleted_at IS NULL
	`, prev.ID).Scan(&activeUsers); err != nil {
		return fmt.Errorf("verificar vínculos do papel: %w", err)
	}
	if activeUsers > 0 {
		return ErrRoleInUse
	}

	if _, err := tx.Exec(`DELETE FROM user_roles WHERE role_id = ?`, prev.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM role_permissions WHERE role_id = ?`, prev.ID); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM roles WHERE id = ?`, prev.ID)
	if err != nil {
		return fmt.Errorf("excluir papel: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrRoleNotFound
	}

	_, nowStr := formatUTCNow()
	if err := recordRoleAudit(tx, actorID, prev.ID, "delete", prev, nil, nowStr); err != nil {
		return err
	}
	return tx.Commit()
}
