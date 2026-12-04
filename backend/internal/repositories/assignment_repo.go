package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// Erros de domínio para alocações, liderança e validação de escopo de RDO.
var (
	ErrAssignmentNotFound     = errors.New("alocação não encontrada")
	ErrDuplicateAssignment    = errors.New("já existe alocação vigente para este alvo e papel")
	ErrTargetClosedForUpdates = errors.New("OS ou atividade concluída/cancelada não aceita alterações")
	ErrActivityOutOfScope     = errors.New("usuário não possui vínculo vigente para apontar RDO nesta atividade")
	ErrTeamNotFound           = errors.New("equipe não encontrada ou inativa")
)

func nullableString(v string) any {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" {
		return nil
	}
	return trimmed
}

// ============================================================================
// CONTEXTO OPERACIONAL DO USUÁRIO (/api/v1/auth/me)
// ============================================================================

// GetOperationalContext resolve `worker_id`, `order_number` e `visibility_scope`
// (`global` | `leader` | `activity` | `none`) sem alterar o modelo de permissões RBAC.
func (r *Repository) GetOperationalContext(userID, role string) (models.OperationalContext, error) {
	ctx := models.OperationalContext{VisibilityScope: "none"}
	normalizedRole := strings.ToLower(strings.TrimSpace(role))
	isGlobal := normalizedRole == "admin" || normalizedRole == "gerente"
	if isGlobal {
		ctx.VisibilityScope = "global"
	}

	var workerID, orderNumber string
	err := r.db.QueryRow(`
		SELECT id, order_number
		FROM workers
		WHERE user_id = ? AND deleted_at IS NULL AND status = 'active'
		LIMIT 1
	`, userID).Scan(&workerID, &orderNumber)
	if errors.Is(err, sql.ErrNoRows) {
		return ctx, nil
	}
	if err != nil {
		return ctx, fmt.Errorf("consultar worker vinculado ao usuário: %w", err)
	}
	ctx.WorkerID = &workerID
	ctx.OrderNumber = orderNumber
	if isGlobal {
		return ctx, nil
	}

	// Verifica se o trabalhador exerce liderança (titular ou colíder) vigente em alguma OS ou atividade.
	var hasLeadership int
	query := `
		SELECT EXISTS (
			SELECT 1 FROM work_order_assignments wa
			WHERE wa.assignment_role IN ('leader','co_leader')
				AND ` + workerAssignmentScope("wa") + `
			UNION ALL
			SELECT 1 FROM activity_assignments aa
			WHERE aa.assignment_role IN ('leader','co_leader')
				AND ` + workerAssignmentScope("aa") + `
		)
	`
	args := append(workerAssignmentArgs(userID), workerAssignmentArgs(userID)...)
	if err := r.db.QueryRow(query, args...).Scan(&hasLeadership); err != nil {
		return ctx, fmt.Errorf("verificar escopo de liderança: %w", err)
	}
	if hasLeadership == 1 {
		ctx.VisibilityScope = "leader"
	} else {
		ctx.VisibilityScope = "activity"
	}
	return ctx, nil
}

// ============================================================================
// LEITURA DE ALOCAÇÕES (OS e Atividades)
// ============================================================================

func scanAssignment(scanner interface{ Scan(...any) error }, targetType string) (models.Assignment, error) {
	var a models.Assignment
	var workerID, teamID, startDate, endDate sql.NullString
	var isActiveInt int
	var createdAt string

	a.TargetType = targetType
	if err := scanner.Scan(
		&a.ID, &a.TargetID,
		&workerID, &a.OrderNumber, &a.WorkerName,
		&teamID, &a.TeamName,
		&a.AssignmentRole, &startDate, &endDate, &isActiveInt, &createdAt,
	); err != nil {
		return a, err
	}
	if workerID.Valid {
		a.WorkerID = &workerID.String
	}
	if teamID.Valid {
		a.TeamID = &teamID.String
	}
	if startDate.Valid {
		a.StartDate = &startDate.String
	}
	if endDate.Valid {
		a.EndDate = &endDate.String
	}
	a.IsActive = isActiveInt == 1
	parsedCreatedAt, err := parseTime(createdAt)
	if err != nil {
		return a, fmt.Errorf("interpretar created_at da alocação: %w", err)
	}
	a.CreatedAt = parsedCreatedAt
	return a, nil
}

// ListWorkOrderAssignments lista alocações ativas e históricas de uma Ordem de Serviço.
func (r *Repository) ListWorkOrderAssignments(workOrderID string) ([]models.Assignment, error) {
	rows, err := r.db.Query(`
		SELECT
			wa.id, wa.work_order_id,
			wa.worker_id, COALESCE(w.order_number, ''), COALESCE(w.name, ''),
			wa.team_id, COALESCE(t.name, ''),
			wa.assignment_role, wa.start_date, wa.end_date,
			CASE WHEN (wa.start_date IS NULL OR wa.start_date <= date('now'))
			          AND (wa.end_date IS NULL OR wa.end_date >= date('now'))
			     THEN 1 ELSE 0 END AS is_active,
			wa.created_at
		FROM work_order_assignments wa
		LEFT JOIN workers w ON w.id = wa.worker_id
		LEFT JOIN teams t ON t.id = wa.team_id
		WHERE wa.work_order_id = ?
		ORDER BY is_active DESC, wa.created_at DESC
	`, workOrderID)
	if err != nil {
		return nil, fmt.Errorf("listar alocações da OS: %w", err)
	}
	defer rows.Close()

	items := make([]models.Assignment, 0)
	for rows.Next() {
		item, err := scanAssignment(rows, "work_order")
		if err != nil {
			return nil, fmt.Errorf("ler alocação da OS: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListActivityAssignments lista alocações ativas e históricas de uma Atividade.
func (r *Repository) ListActivityAssignments(activityID string) ([]models.Assignment, error) {
	rows, err := r.db.Query(`
		SELECT
			aa.id, aa.activity_id,
			aa.worker_id, COALESCE(w.order_number, ''), COALESCE(w.name, ''),
			aa.team_id, COALESCE(t.name, ''),
			aa.assignment_role, aa.start_date, aa.end_date,
			CASE WHEN (aa.start_date IS NULL OR aa.start_date <= date('now'))
			          AND (aa.end_date IS NULL OR aa.end_date >= date('now'))
			     THEN 1 ELSE 0 END AS is_active,
			aa.created_at
		FROM activity_assignments aa
		LEFT JOIN workers w ON w.id = aa.worker_id
		LEFT JOIN teams t ON t.id = aa.team_id
		WHERE aa.activity_id = ?
		ORDER BY is_active DESC, aa.created_at DESC
	`, activityID)
	if err != nil {
		return nil, fmt.Errorf("listar alocações da atividade: %w", err)
	}
	defer rows.Close()

	items := make([]models.Assignment, 0)
	for rows.Next() {
		item, err := scanAssignment(rows, "activity")
		if err != nil {
			return nil, fmt.Errorf("ler alocação da atividade: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
