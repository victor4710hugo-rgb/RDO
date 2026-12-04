package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const teamMemberSelect = `
	SELECT tm.id, tm.team_id, tm.worker_id, w.order_number, w.name,
	       COALESCE(w.job_title, ''), COALESCE(tm.member_role, ''), tm.start_date, tm.end_date
	FROM team_members tm
	JOIN workers w ON w.id = tm.worker_id
`

func scanTeamMember(scanner interface{ Scan(...any) error }) (models.TeamMember, error) {
	var member models.TeamMember
	var endDate sql.NullString
	if err := scanner.Scan(
		&member.ID, &member.TeamID, &member.WorkerID, &member.OrderNumber,
		&member.WorkerName, &member.JobTitle, &member.MemberRole,
		&member.StartDate, &endDate,
	); err != nil {
		return member, err
	}
	if endDate.Valid {
		member.EndDate = &endDate.String
	}
	return member, nil
}

// ListTeamMembers lista vínculos ativos e históricos de uma equipe.
func (r *Repository) ListTeamMembers(teamID string) ([]models.TeamMember, error) {
	var exists int
	if err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM teams WHERE id = ?)`, teamID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("consultar equipe: %w", err)
	}
	if exists == 0 {
		return nil, ErrTeamNotFound
	}
	rows, err := r.db.Query(teamMemberSelect+`
		WHERE tm.team_id = ?
		ORDER BY (tm.end_date IS NULL) DESC, tm.start_date DESC, w.name ASC
	`, teamID)
	if err != nil {
		return nil, fmt.Errorf("listar membros da equipe: %w", err)
	}
	defer rows.Close()

	members := make([]models.TeamMember, 0)
	for rows.Next() {
		member, err := scanTeamMember(rows)
		if err != nil {
			return nil, fmt.Errorf("ler membro da equipe: %w", err)
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

// AddTeamMember vincula pessoa ativa a equipe e grava auditoria na mesma transação.
func (r *Repository) AddTeamMember(actorID, teamID, workerID, memberRole, startDate string) (models.TeamMember, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.TeamMember{}, err
	}
	defer tx.Rollback()

	var teamStatus string
	if err := tx.QueryRow(`SELECT status FROM teams WHERE id = ?`, teamID).Scan(&teamStatus); errors.Is(err, sql.ErrNoRows) {
		return models.TeamMember{}, ErrTeamNotFound
	} else if err != nil {
		return models.TeamMember{}, fmt.Errorf("consultar equipe: %w", err)
	}
	if teamStatus != "active" {
		return models.TeamMember{}, ErrTeamNotFound
	}
	var member models.TeamMember
	if err := tx.QueryRow(`
		SELECT order_number, name, COALESCE(job_title, '')
		FROM workers WHERE id = ? AND deleted_at IS NULL AND status = 'active'
	`, workerID).Scan(&member.OrderNumber, &member.WorkerName, &member.JobTitle); errors.Is(err, sql.ErrNoRows) {
		return models.TeamMember{}, ErrWorkerNotFound
	} else if err != nil {
		return models.TeamMember{}, fmt.Errorf("consultar pessoa: %w", err)
	}

	_, nowText := formatUTCNow()
	member.ID = uuid.NewString()
	member.TeamID, member.WorkerID = teamID, workerID
	member.MemberRole, member.StartDate = memberRole, startDate
	if _, err := tx.Exec(`
		INSERT INTO team_members (id, team_id, worker_id, member_role, start_date, end_date, created_at)
		VALUES (?, ?, ?, ?, ?, NULL, ?)
	`, member.ID, teamID, workerID, nullableStr(memberRole), startDate, nowText); err != nil {
		if isUniqueConstraintError(err) {
			return models.TeamMember{}, ErrMemberAlreadyActive
		}
		return models.TeamMember{}, fmt.Errorf("adicionar membro à equipe: %w", classifyReferenceWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "team_member", member.ID, "create", nil, member, nowText); err != nil {
		return models.TeamMember{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.TeamMember{}, err
	}
	return member, nil
}

// CloseTeamMember encerra um vínculo ativo sem excluir seu histórico.
func (r *Repository) CloseTeamMember(actorID, teamID, memberID, endDate string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	previous, err := scanTeamMember(tx.QueryRow(teamMemberSelect+`
		WHERE tm.id = ? AND tm.team_id = ? AND tm.end_date IS NULL
	`, memberID, teamID))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTeamMemberNotFound
	}
	if err != nil {
		return fmt.Errorf("consultar vínculo de equipe: %w", err)
	}
	if endDate < previous.StartDate {
		return ErrInvalidTeamMemberPeriod
	}
	_, nowText := formatUTCNow()
	result, err := tx.Exec(`
		UPDATE team_members SET end_date = ? WHERE id = ? AND team_id = ? AND end_date IS NULL
	`, endDate, memberID, teamID)
	if err != nil {
		return fmt.Errorf("encerrar membro da equipe: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("verificar encerramento do vínculo: %w", err)
	} else if count == 0 {
		return ErrTeamMemberNotFound
	}
	next := previous
	next.EndDate = &endDate
	if err := recordEntityAudit(tx, actorID, "team_member", memberID, "close", previous, next, nowText); err != nil {
		return err
	}
	return tx.Commit()
}
