package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func bindUserRole(tx *sql.Tx, userID, roleName, nowStr string) error {
	var roleID string
	if err := tx.QueryRow(`SELECT id FROM roles WHERE LOWER(name) = LOWER(?)`, roleName).Scan(&roleID); err != nil {
		return fmt.Errorf("buscar papel %s: %w", roleName, err)
	}
	if _, err := tx.Exec(`DELETE FROM user_roles WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("limpar papel anterior: %w", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO user_roles (user_id, role_id, created_at) VALUES (?, ?, ?)`,
		userID, roleID, nowStr,
	); err != nil {
		return fmt.Errorf("vincular papel: %w", err)
	}
	return nil
}

// CreateUser insere o usuário e vincula o papel em uma única transação.
// Reativa o registro se o e-mail pertencer a um usuário excluído logicamente.
func (r *Repository) CreateUser(u models.User) (models.User, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	if u.Status == "" {
		u.Status = "active"
	}

	var existingID, existingCreatedAt string
	var existingAuthVersion int
	err = tx.QueryRow(
		`SELECT id, created_at, auth_version FROM users WHERE LOWER(email) = LOWER(?) AND deleted_at IS NOT NULL`,
		u.Email,
	).Scan(&existingID, &existingCreatedAt, &existingAuthVersion)

	switch {
	case err == nil:
		u.ID = existingID
		if u.CreatedAt, err = parseTime(existingCreatedAt); err != nil {
			u.CreatedAt = now
		}
		u.UpdatedAt = now
		u.AuthVersion = existingAuthVersion + 1

		if _, err = tx.Exec(
			`UPDATE users SET name = ?, email = ?, status = ?, password_hash = ?, auth_version = ?, deleted_at = NULL, updated_at = ? WHERE id = ?`,
			u.Name, u.Email, u.Status, u.PasswordHash, u.AuthVersion, nowStr, u.ID,
		); err != nil {
			return u, fmt.Errorf("reativar usuário: %w", err)
		}

	case errors.Is(err, sql.ErrNoRows):
		u.CreatedAt, u.UpdatedAt = now, now
		u.AuthVersion = 1
		_, err = tx.Exec(
			`INSERT INTO users (id, name, email, status, password_hash, auth_version, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, u.Name, u.Email, u.Status, u.PasswordHash, u.AuthVersion, nowStr, nowStr,
		)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return u, ErrEmailExists
			}
			return u, fmt.Errorf("inserir usuário: %w", err)
		}

	default:
		return u, fmt.Errorf("verificar e-mail existente: %w", err)
	}

	if err := bindUserRole(tx, u.ID, u.Role, nowStr); err != nil {
		return u, err
	}
	return u, tx.Commit()
}

// UpdateUser atualiza dados, papel e opcionalmente incrementa auth_version para revogar JWTs ativos.
func (r *Repository) UpdateUser(u models.User, bumpAuthVersion bool) (models.User, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	u.UpdatedAt = now
	if bumpAuthVersion {
		u.AuthVersion++
	}

	var res sql.Result
	if u.PasswordHash != "" {
		res, err = tx.Exec(
			`UPDATE users SET name = ?, email = ?, status = ?, password_hash = ?, auth_version = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
			u.Name, u.Email, u.Status, u.PasswordHash, u.AuthVersion, nowStr, u.ID,
		)
	} else {
		res, err = tx.Exec(
			`UPDATE users SET name = ?, email = ?, status = ?, auth_version = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
			u.Name, u.Email, u.Status, u.AuthVersion, nowStr, u.ID,
		)
	}
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return u, ErrEmailExists
		}
		return u, fmt.Errorf("atualizar usuário: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return u, ErrUserNotFound
	}

	if err := bindUserRole(tx, u.ID, u.Role, nowStr); err != nil {
		return u, err
	}
	return u, tx.Commit()
}

// DeleteUser faz exclusão lógica (soft delete), marca status como 'inactive' e revoga sessões.
func (r *Repository) DeleteUser(id string) error {
	_, nowStr := formatUTCNow()
	res, err := r.db.Exec(
		`UPDATE users SET deleted_at = ?, status = 'inactive', auth_version = auth_version + 1, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		nowStr, nowStr, id,
	)
	if err != nil {
		return fmt.Errorf("excluir usuário: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrUserNotFound
	}
	return nil
}
