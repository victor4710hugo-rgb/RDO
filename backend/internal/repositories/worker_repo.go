package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrWorkerNotFound       = errors.New("trabalhador não encontrado")
	ErrWorkerUserNotFound   = errors.New("usuário não encontrado")
	ErrWorkerUserAlreadySet = errors.New("usuário já vinculado a outro trabalhador")
)

// LinkWorkerUser vincula uma conta existente a um trabalhador e respeita a unicidade.
func (r *Repository) LinkWorkerUser(workerID, userID string) error {
	_, nowStr := formatUTCNow()
	result, err := r.db.Exec(`
		UPDATE workers
		SET user_id = ?, updated_at = ?
		WHERE id = ?
			AND EXISTS (SELECT 1 FROM users WHERE id = ? AND deleted_at IS NULL)
			AND NOT EXISTS (SELECT 1 FROM workers WHERE user_id = ? AND id <> ?)
	`, userID, nowStr, workerID, userID, userID, workerID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ErrWorkerUserAlreadySet
		}
		return fmt.Errorf("vincular usuário ao trabalhador: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verificar vínculo do trabalhador: %w", err)
	} else if count > 0 {
		return nil
	}

	var existingUser sql.NullString
	err = r.db.QueryRow(`SELECT user_id FROM workers WHERE id = ?`, workerID).Scan(&existingUser)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrWorkerNotFound
	}
	if err != nil {
		return fmt.Errorf("consultar trabalhador: %w", err)
	}
	if existingUser.Valid && existingUser.String == userID {
		return nil
	}
	var exists int
	if err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id = ? AND deleted_at IS NULL)`, userID).Scan(&exists); err != nil {
		return fmt.Errorf("consultar usuário: %w", err)
	}
	if exists == 0 {
		return ErrWorkerUserNotFound
	}
	return ErrWorkerUserAlreadySet
}
