package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

var (
	ErrClientNotFound        = errors.New("cliente não encontrado")
	ErrProjectNotFound       = errors.New("projeto não encontrado")
	ErrWorkOrderNotFound     = errors.New("ordem de serviço não encontrada")
	ErrActivityNotFound      = errors.New("atividade não encontrada")
	ErrWorkOrderNumberExists = errors.New("já existe uma OS com este número neste projeto")
	ErrInvalidOperationRef   = errors.New("referência informada (cliente, projeto, organização, pessoa, equipe ou OS) não existe")
)

const projectSelect = `
	SELECT
		p.id, p.client_id, c.name, p.name,
		COALESCE(p.description, ''), COALESCE(p.start_date, ''), COALESCE(p.end_date, ''),
		p.workforce_control_mode, p.status, p.created_at, p.updated_at
	FROM projects p
	INNER JOIN clients c ON c.id = p.client_id
`

func scanProject(scanner interface{ Scan(...any) error }) (models.Project, error) {
	var p models.Project
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&p.ID, &p.ClientID, &p.ClientName, &p.Name,
		&p.Description, &p.StartDate, &p.EndDate,
		&p.WorkforceControlMode, &p.Status, &createdAt, &updatedAt,
	); err != nil {
		return p, err
	}
	var err error
	if p.CreatedAt, err = parseTime(createdAt); err != nil {
		return p, err
	}
	if p.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return p, err
	}
	return p, nil
}

// ListClients retorna clientes ativos não excluídos.
func (r *Repository) ListClients() ([]models.Client, error) {
	rows, err := r.db.Query(`
		SELECT id, name, status, created_at, updated_at
		FROM clients
		WHERE deleted_at IS NULL
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	defer rows.Close()

	clients := make([]models.Client, 0)
	for rows.Next() {
		var c models.Client
		var createdAt, updatedAt string
		if err := rows.Scan(&c.ID, &c.Name, &c.Status, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("ler cliente: %w", err)
		}
		if c.CreatedAt, err = parseTime(createdAt); err != nil {
			return nil, err
		}
		if c.UpdatedAt, err = parseTime(updatedAt); err != nil {
			return nil, err
		}
		clients = append(clients, c)
	}
	return clients, rows.Err()
}

// ListProjects retorna todos os projetos não excluídos com nome do cliente.
func (r *Repository) ListProjects() ([]models.Project, error) {
	rows, err := r.db.Query(projectSelect + ` WHERE p.deleted_at IS NULL ORDER BY p.name`)
	if err != nil {
		return nil, fmt.Errorf("listar projetos: %w", err)
	}
	defer rows.Close()

	projects := make([]models.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("ler projeto: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// ListProjectsByUser retorna projetos com alocações visíveis ao trabalhador do usuário.
func (r *Repository) ListProjectsByUser(userID string) ([]models.Project, error) {
	query := projectSelect + `
		WHERE p.deleted_at IS NULL AND (
			EXISTS (
				SELECT 1
				FROM work_orders wo
				JOIN work_order_assignments wa ON wa.work_order_id = wo.id
				WHERE wo.project_id = p.id AND wo.deleted_at IS NULL
					AND ` + workerAssignmentScope("wa") + `
			)
			OR EXISTS (
				SELECT 1
				FROM work_orders wo
				JOIN activities a ON a.work_order_id = wo.id
				JOIN activity_assignments aa ON aa.activity_id = a.id
				WHERE wo.project_id = p.id AND wo.deleted_at IS NULL
					AND a.deleted_at IS NULL AND ` + workerAssignmentScope("aa") + `
			)
		)
		ORDER BY p.name`
	args := append(workerAssignmentArgs(userID), workerAssignmentArgs(userID)...)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar projetos por trabalhador: %w", err)
	}
	defer rows.Close()

	projects := make([]models.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("ler projeto: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// GetProjectByID busca um projeto não excluído pelo identificador.
func (r *Repository) GetProjectByID(id string) (models.Project, error) {
	p, err := scanProject(r.db.QueryRow(projectSelect+` WHERE p.id = ? AND p.deleted_at IS NULL`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrProjectNotFound
	}
	return p, err
}
