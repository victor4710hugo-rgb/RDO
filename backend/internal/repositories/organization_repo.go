package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

const organizationSelect = `
	SELECT id, name, COALESCE(document, ''), organization_type,
	       COALESCE(email, ''), COALESCE(phone, ''), status, created_at, updated_at
	FROM organizations
`

func scanOrganization(scanner interface{ Scan(...any) error }) (models.Organization, error) {
	var org models.Organization
	var createdAt, updatedAt string
	if err := scanner.Scan(
		&org.ID, &org.Name, &org.Document, &org.OrganizationType,
		&org.Email, &org.Phone, &org.Status, &createdAt, &updatedAt,
	); err != nil {
		return org, err
	}
	var err error
	if org.CreatedAt, err = parseTime(createdAt); err != nil {
		return org, err
	}
	if org.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return org, err
	}
	return org, nil
}

// ListOrganizations lista organizações ordenadas por nome.
func (r *Repository) ListOrganizations() ([]models.Organization, error) {
	rows, err := r.db.Query(organizationSelect + ` ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listar organizações: %w", err)
	}
	defer rows.Close()

	items := make([]models.Organization, 0)
	for rows.Next() {
		org, err := scanOrganization(rows)
		if err != nil {
			return nil, fmt.Errorf("ler organização: %w", err)
		}
		items = append(items, org)
	}
	return items, rows.Err()
}

// CreateOrganization cadastra uma empresa com auditoria transacional.
func (r *Repository) CreateOrganization(actorID string, org models.Organization) (models.Organization, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return org, err
	}
	defer tx.Rollback()

	now, nowText := formatUTCNow()
	org.ID = uuid.NewString()
	org.CreatedAt, org.UpdatedAt = now, now
	if org.Status == "" {
		org.Status = "active"
	}
	if _, err := tx.Exec(`
		INSERT INTO organizations (
			id, name, document, organization_type, email, phone, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, org.ID, org.Name, nullableStr(org.Document), org.OrganizationType,
		nullableStr(org.Email), nullableStr(org.Phone), org.Status, nowText, nowText); err != nil {
		return org, fmt.Errorf("inserir organização: %w", classifyReferenceWriteErr(err))
	}
	if err := recordEntityAudit(tx, actorID, "organization", org.ID, "create", nil, org, nowText); err != nil {
		return org, err
	}
	if err := tx.Commit(); err != nil {
		return org, err
	}
	return org, nil
}

// UpdateOrganization atualiza uma organização e registra os valores anteriores.
func (r *Repository) UpdateOrganization(actorID string, org models.Organization) (models.Organization, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return org, err
	}
	defer tx.Rollback()

	previous, err := scanOrganization(tx.QueryRow(organizationSelect+` WHERE id = ?`, org.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return org, ErrOrgNotFound
	}
	if err != nil {
		return org, fmt.Errorf("consultar organização: %w", err)
	}
	now, nowText := formatUTCNow()
	result, err := tx.Exec(`
		UPDATE organizations
		SET name = ?, document = ?, organization_type = ?, email = ?, phone = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, org.Name, nullableStr(org.Document), org.OrganizationType,
		nullableStr(org.Email), nullableStr(org.Phone), org.Status, nowText, org.ID)
	if err != nil {
		return org, fmt.Errorf("atualizar organização: %w", classifyReferenceWriteErr(err))
	}
	if count, err := result.RowsAffected(); err != nil {
		return org, fmt.Errorf("verificar atualização da organização: %w", err)
	} else if count == 0 {
		return org, ErrOrgNotFound
	}
	org.CreatedAt = previous.CreatedAt
	org.UpdatedAt = now
	if err := recordEntityAudit(tx, actorID, "organization", org.ID, "update", previous, org, nowText); err != nil {
		return org, err
	}
	if err := tx.Commit(); err != nil {
		return org, err
	}
	return org, nil
}
