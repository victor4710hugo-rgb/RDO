package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

var (
	ErrRoleNotFound      = errors.New("papel não encontrado")
	ErrRoleNameExists    = errors.New("já existe um papel com este nome")
	ErrRoleInUse         = errors.New("não é possível excluir papel vinculado a usuários ativos")
	ErrUnknownPermission = errors.New("permissão informada não existe")
)

// ListPermissions retorna todo o catálogo de permissões ordenado por código.
func (r *Repository) ListPermissions() ([]models.Permission, error) {
	rows, err := r.db.Query(`SELECT id, code, COALESCE(description, '') FROM permissions ORDER BY code`)
	if err != nil {
		return nil, fmt.Errorf("listar permissões: %w", err)
	}
	defer rows.Close()

	perms := make([]models.Permission, 0)
	for rows.Next() {
		var p models.Permission
		if err := rows.Scan(&p.ID, &p.Code, &p.Description); err != nil {
			return nil, fmt.Errorf("ler permissão: %w", err)
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

func (r *Repository) listRolePermissionCodes(roleID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT p.code
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = ?
		ORDER BY p.code
	`, roleID)
	if err != nil {
		return nil, fmt.Errorf("listar permissões do papel: %w", err)
	}
	defer rows.Close()

	codes := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

// ListRoles lista todos os papéis com contagem de usuários ativos e permissões.
func (r *Repository) ListRoles() ([]models.Role, error) {
	const query = `
		SELECT
			r.id,
			r.name,
			COALESCE(r.description, ''),
			r.created_at,
			(
				SELECT COUNT(*)
				FROM user_roles ur
				JOIN users u ON u.id = ur.user_id
				WHERE ur.role_id = r.id AND u.deleted_at IS NULL
			) AS users_count
		FROM roles r
		ORDER BY CASE WHEN LOWER(r.name) = 'admin' THEN 0 ELSE 1 END, LOWER(r.name)
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("listar papéis: %w", err)
	}
	defer rows.Close()

	roles := make([]models.Role, 0)
	for rows.Next() {
		var role models.Role
		var createdAt string
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &createdAt, &role.UsersCount); err != nil {
			return nil, fmt.Errorf("ler papel: %w", err)
		}
		if role.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, fmt.Errorf("converter created_at do papel: %w", err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range roles {
		if roles[i].Permissions, err = r.listRolePermissionCodes(roles[i].ID); err != nil {
			return nil, err
		}
	}
	return roles, nil
}

// GetRoleByID busca um papel específico com suas permissões e contagem de usuários ativos.
func (r *Repository) GetRoleByID(id string) (models.Role, error) {
	var role models.Role
	var createdAt string
	err := r.db.QueryRow(`
		SELECT
			r.id,
			r.name,
			COALESCE(r.description, ''),
			r.created_at,
			(
				SELECT COUNT(*)
				FROM user_roles ur
				JOIN users u ON u.id = ur.user_id
				WHERE ur.role_id = r.id AND u.deleted_at IS NULL
			) AS users_count
		FROM roles r
		WHERE r.id = ?
	`, id).Scan(&role.ID, &role.Name, &role.Description, &createdAt, &role.UsersCount)
	if errors.Is(err, sql.ErrNoRows) {
		return role, ErrRoleNotFound
	}
	if err != nil {
		return role, fmt.Errorf("buscar papel: %w", err)
	}
	if role.CreatedAt, err = parseTime(createdAt); err != nil {
		return role, err
	}
	role.Permissions, err = r.listRolePermissionCodes(role.ID)
	return role, err
}

// RoleExistsByName verifica se existe papel cadastrado com o nome informado (case-insensitive).
func (r *Repository) RoleExistsByName(name string) (bool, error) {
	var count int
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM roles WHERE LOWER(name) = LOWER(?)`, name).Scan(&count); err != nil {
		return false, fmt.Errorf("verificar papel: %w", err)
	}
	return count > 0, nil
}

// ListPermissionsByUserID retorna os códigos de permissão efetivos do usuário.
func (r *Repository) ListPermissionsByUserID(userID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = ?
		ORDER BY p.code
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("listar permissões do usuário: %w", err)
	}
	defer rows.Close()

	codes := make([]string, 0)
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}
