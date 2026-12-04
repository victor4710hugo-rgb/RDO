package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const teamSelect = `
	SELECT id, organization_id, name, team_type, COALESCE(description, ''), status
	FROM teams
`

func scanTeam(scanner interface{ Scan(...any) error }) (models.Team, error) {
	var team models.Team
	var orgID sql.NullString
	if err := scanner.Scan(
		&team.ID, &orgID, &team.Name, &team.TeamType, &team.Description, &team.Status,
	); err != nil {
		return team, err
	}
	if orgID.Valid {
		team.OrganizationID = &orgID.String
	}
	return team, nil
}

// CreateTeam cadastra uma equipe opcionalmente vinculada a uma organização.
func (r *Repository) CreateTeam(actorID string, team models.Team) (models.Team, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return team, err
	}
	defer tx.Rollback()

	_, nowText := formatUTCNow()
	team.ID = uuid.NewString()
	if team.Status == "" {
		team.Status = "active"
	}
	if _, err := tx.Exec(`
		INSERT INTO teams (id, organization_id, name, team_type, description, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, team.ID, team.OrganizationID, team.Name, team.TeamType, nullableStr(team.Description),
		team.Status, nowText, nowText); err != nil {
		return team, fmt.Errorf("inserir equipe: %w", classifyReferenceWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "team", team.ID, "create", nil, team, nowText); err != nil {
		return team, err
	}
	if err := tx.Commit(); err != nil {
		return team, err
	}
	return team, nil
}

// UpdateTeam atualiza os dados da equipe e audita a alteração.
func (r *Repository) UpdateTeam(actorID string, team models.Team) (models.Team, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return team, err
	}
	defer tx.Rollback()

	previous, err := scanTeam(tx.QueryRow(teamSelect+` WHERE id = ?`, team.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return team, ErrTeamNotFound
	}
	if err != nil {
		return team, fmt.Errorf("consultar equipe: %w", err)
	}
	_, nowText := formatUTCNow()
	result, err := tx.Exec(`
		UPDATE teams
		SET organization_id = ?, name = ?, team_type = ?, description = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, team.OrganizationID, team.Name, team.TeamType, nullableStr(team.Description),
		team.Status, nowText, team.ID)
	if err != nil {
		return team, fmt.Errorf("atualizar equipe: %w", classifyReferenceWriteErr(err))
	}
	if count, err := result.RowsAffected(); err != nil {
		return team, fmt.Errorf("verificar atualização da equipe: %w", err)
	} else if count == 0 {
		return team, ErrTeamNotFound
	}
	if err := recordEntityAudit(tx, actorID, "team", team.ID, "update", previous, team, nowText); err != nil {
		return team, err
	}
	if err := tx.Commit(); err != nil {
		return team, err
	}
	return team, nil
}

// DeleteTeam inativa uma equipe preservando seus vínculos históricos.
func (r *Repository) DeleteTeam(actorID, id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	previous, err := scanTeam(tx.QueryRow(teamSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTeamNotFound
	}
	if err != nil {
		return fmt.Errorf("consultar equipe: %w", err)
	}
	_, nowText := formatUTCNow()
	if _, err := tx.Exec(`UPDATE teams SET status = 'inactive', updated_at = ? WHERE id = ?`, nowText, id); err != nil {
		return fmt.Errorf("inativar equipe: %w", err)
	}
	next := previous
	next.Status = "inactive"
	if err := recordEntityAudit(tx, actorID, "team", id, "delete", previous, next, nowText); err != nil {
		return err
	}
	return tx.Commit()
}
