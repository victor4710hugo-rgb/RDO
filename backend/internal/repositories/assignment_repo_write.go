package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// ============================================================================
// CRIAÇÃO, PRORROGAÇÃO E ENCERRAMENTO DE ALOCAÇÕES (COM AUDITORIA E ALERTAS)
// ============================================================================

// CreateAssignment persiste alocação em OS ou Atividade e grava trilha em `audit_logs`.
func (r *Repository) CreateAssignment(actorID, targetType, targetID string, in models.AssignmentInput) (models.Assignment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Assignment{}, err
	}
	defer tx.Rollback()

	if err := validateAssignmentTargetTx(tx, targetType, targetID); err != nil {
		return models.Assignment{}, err
	}
	if err := validateAssignmentAssigneeTx(tx, in.WorkerID, in.TeamID); err != nil {
		return models.Assignment{}, err
	}
	if err := checkDuplicateActiveAssignmentTx(tx, targetType, targetID, in); err != nil {
		return models.Assignment{}, err
	}

	id := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	table, fkCol := assignmentTableInfo(targetType)
	query := fmt.Sprintf(`
		INSERT INTO %s (id, %s, worker_id, team_id, user_id, assignment_role, start_date, end_date, created_at)
		VALUES (?, ?, ?, ?, NULL, ?, ?, ?, ?)
	`, table, fkCol)
	if _, err := tx.Exec(query, id, targetID, in.WorkerID, in.TeamID, in.AssignmentRole,
		nullableString(in.StartDate), nullableString(in.EndDate), now); err != nil {
		return models.Assignment{}, fmt.Errorf("inserir alocação: %w", err)
	}

	newJSON, err := json.Marshal(map[string]any{
		"target_type":     targetType,
		"target_id":       targetID,
		"worker_id":       in.WorkerID,
		"team_id":         in.TeamID,
		"assignment_role": in.AssignmentRole,
		"start_date":      nullableString(in.StartDate),
		"end_date":        nullableString(in.EndDate),
	})
	if err != nil {
		return models.Assignment{}, fmt.Errorf("serializar auditoria da alocação: %w", err)
	}
	if err := insertAssignmentAuditTx(tx, actorID, id, "create", nil, string(newJSON), now); err != nil {
		return models.Assignment{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.Assignment{}, err
	}
	return r.findAssignmentByID(targetType, targetID, id)
}

// ExtendAssignment atualiza `end_date` (prorrogação ou remoção de prazo) no mesmo vínculo.
func (r *Repository) ExtendAssignment(actorID, targetType, targetID, assignmentID string, endDate *string) (models.Assignment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.Assignment{}, err
	}
	defer tx.Rollback()

	table, fkCol := assignmentTableInfo(targetType)
	var prevStart, prevEnd sql.NullString
	err = tx.QueryRow(
		fmt.Sprintf(`SELECT start_date, end_date FROM %s WHERE id = ? AND %s = ?`, table, fkCol),
		assignmentID, targetID,
	).Scan(&prevStart, &prevEnd)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Assignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return models.Assignment{}, fmt.Errorf("consultar alocação para prorrogar: %w", err)
	}

	var nextEndVal any
	if endDate != nil && strings.TrimSpace(*endDate) != "" {
		trimmed := strings.TrimSpace(*endDate)
		if prevStart.Valid && trimmed < prevStart.String {
			return models.Assignment{}, fmt.Errorf("data final (%s) não pode ser anterior ao início (%s)", trimmed, prevStart.String)
		}
		nextEndVal = trimmed
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		fmt.Sprintf(`UPDATE %s SET end_date = ? WHERE id = ? AND %s = ?`, table, fkCol),
		nextEndVal, assignmentID, targetID,
	); err != nil {
		return models.Assignment{}, fmt.Errorf("prorrogar alocação: %w", err)
	}

	var previousEnd any
	if prevEnd.Valid {
		previousEnd = prevEnd.String
	}
	oldJSON, err := json.Marshal(map[string]any{"end_date": previousEnd})
	if err != nil {
		return models.Assignment{}, fmt.Errorf("serializar auditoria anterior: %w", err)
	}
	newJSON, err := json.Marshal(map[string]any{"end_date": nextEndVal})
	if err != nil {
		return models.Assignment{}, fmt.Errorf("serializar auditoria atual: %w", err)
	}
	oldStr := string(oldJSON)
	if err := insertAssignmentAuditTx(tx, actorID, assignmentID, "update", &oldStr, string(newJSON), now); err != nil {
		return models.Assignment{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.Assignment{}, err
	}
	return r.findAssignmentByID(targetType, targetID, assignmentID)
}

// CloseAssignment encerra uma alocação preenchendo `end_date` (sem apagar o histórico)
// e gera notificação para a gerência caso a frente fique sem líder ou colíder vigente.
func (r *Repository) CloseAssignment(actorID, targetType, targetID, assignmentID, endDate string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	table, fkCol := assignmentTableInfo(targetType)
	var prevRole string
	var prevEnd sql.NullString
	err = tx.QueryRow(
		fmt.Sprintf(`SELECT assignment_role, end_date FROM %s WHERE id = ? AND %s = ?`, table, fkCol),
		assignmentID, targetID,
	).Scan(&prevRole, &prevEnd)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAssignmentNotFound
	}
	if err != nil {
		return fmt.Errorf("consultar alocação para encerrar: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(
		fmt.Sprintf(`UPDATE %s SET end_date = ? WHERE id = ? AND %s = ?`, table, fkCol),
		endDate, assignmentID, targetID,
	); err != nil {
		return fmt.Errorf("encerrar alocação: %w", err)
	}

	var previousEnd any
	if prevEnd.Valid {
		previousEnd = prevEnd.String
	}
	oldJSON, err := json.Marshal(map[string]any{"end_date": previousEnd, "assignment_role": prevRole})
	if err != nil {
		return fmt.Errorf("serializar auditoria anterior: %w", err)
	}
	newJSON, err := json.Marshal(map[string]any{"end_date": endDate, "assignment_role": prevRole})
	if err != nil {
		return fmt.Errorf("serializar auditoria atual: %w", err)
	}
	oldStr := string(oldJSON)
	if err := insertAssignmentAuditTx(tx, actorID, assignmentID, "close", &oldStr, string(newJSON), now); err != nil {
		return err
	}
	if prevRole == "leader" || prevRole == "co_leader" {
		// Se encerrou um líder ou colíder, verifica se a frente ficou órfã de liderança.
		if err := notifyIfOrphanLeadershipTx(tx, targetType, targetID, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
