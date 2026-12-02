package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

var (
	ErrUserNotFound = errors.New("usuário não encontrado")
	ErrEmailExists  = errors.New("e-mail já cadastrado")
)

// userSelect é a base de todas as consultas de usuário.
// O papel (role) vem de user_roles/roles via LEFT JOIN; sem papel vira "".
const userSelect = `
	SELECT u.id, u.name, u.email, COALESCE(r.name, ''), u.status, u.password_hash, u.auth_version, u.created_at, u.updated_at
	FROM users u
	LEFT JOIN user_roles ur ON ur.user_id = u.id
	LEFT JOIN roles r ON r.id = ur.role_id
`

// scanUser lê uma linha (sql.Row ou sql.Rows) para models.User,
// convertendo created_at/updated_at de texto para time.Time.
func scanUser(scanner interface{ Scan(...any) error }) (models.User, error) {
	var u models.User
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&u.ID, &u.Name, &u.Email, &u.Role, &u.Status,
		&u.PasswordHash, &u.AuthVersion, &createdAt, &updatedAt,
	); err != nil {
		return u, err
	}
	var err error
	if u.CreatedAt, err = parseTime(createdAt); err != nil {
		return u, err
	}
	if u.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return u, err
	}
	return u, nil
}

// ListUsers retorna os usuários não excluídos, do mais recente ao mais antigo.
func (r *Repository) ListUsers() ([]models.User, error) {
	rows, err := r.db.Query(userSelect + ` WHERE u.deleted_at IS NULL ORDER BY u.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("listar usuários: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("ler usuário: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// GetUserByID busca um usuário não excluído pelo ID.
// Retorna ErrUserNotFound se não existir.
func (r *Repository) GetUserByID(id string) (models.User, error) {
	row := r.db.QueryRow(userSelect+` WHERE u.id = ? AND u.deleted_at IS NULL`, id)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrUserNotFound
	}
	return u, err
}

// GetUserByEmail busca um usuário não excluído pelo e-mail, sem diferenciar
// maiúsculas de minúsculas. Usado no login (JWT).
func (r *Repository) GetUserByEmail(email string) (models.User, error) {
	row := r.db.QueryRow(userSelect+` WHERE LOWER(u.email) = LOWER(?) AND u.deleted_at IS NULL`, email)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrUserNotFound
	}
	return u, err
}

func formatUTCNow() (time.Time, string) {
	now := time.Now().UTC().Truncate(time.Second)
	return now, now.Format(time.RFC3339)
}
