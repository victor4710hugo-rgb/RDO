package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

var (
	ErrFieldReportNotFound = errors.New("RDO não encontrado")
	ErrVersionConflict     = errors.New("conflito de versão")
	ErrReportNumberExists  = errors.New("já existe um RDO com este número neste projeto")
	ErrInvalidProject      = errors.New("projeto ou vínculo operacional informado não existe ou pertence a outro projeto")
	ErrFieldReportLocked   = errors.New("RDO aprovado ou fechado não pode ser alterado")
)

const fieldReportSelect = `
	SELECT
		id, project_id, report_number, report_date,
		COALESCE(area, ''), COALESCE(weather_condition, ''), COALESCE(weather_notes, ''),
		COALESCE(shift_start, ''), COALESCE(shift_end, ''), COALESCE(general_notes, ''),
		COALESCE(next_shift_instructions, ''), COALESCE(machine_condition, ''),
		status, version, payload, created_by_user_id, submitted_at, approved_at,
		created_at, updated_at
	FROM field_reports
`

func classifyFieldReportWriteErr(err error) error {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unique"):
		return ErrReportNumberExists
	case strings.Contains(msg, "foreign key"):
		return ErrInvalidProject
	default:
		return err
	}
}

func nullableStr(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.TrimSpace(s)
}

func scanFieldReport(scanner interface{ Scan(...any) error }) (models.FieldReport, error) {
	var fr models.FieldReport
	var createdAt, updatedAt string
	err := scanner.Scan(
		&fr.ID, &fr.ProjectID, &fr.ReportNumber, &fr.ReportDate,
		&fr.Area, &fr.WeatherCondition, &fr.WeatherNotes,
		&fr.ShiftStart, &fr.ShiftEnd, &fr.GeneralNotes,
		&fr.NextShiftInstructions, &fr.MachineCondition,
		&fr.Status, &fr.Version, &fr.Payload, &fr.CreatedByUserID,
		&fr.SubmittedAt, &fr.ApprovedAt, &createdAt, &updatedAt,
	)
	if err != nil {
		return fr, err
	}
	if fr.CreatedAt, err = parseTime(createdAt); err != nil {
		return fr, err
	}
	if fr.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return fr, err
	}
	return fr, nil
}

// ListFieldReports consulta todos os RDOs ordenados da data mais recente para a mais antiga.
func (r *Repository) ListFieldReports() ([]models.FieldReport, error) {
	rows, err := r.db.Query(fieldReportSelect + ` ORDER BY report_date DESC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("listar RDOs: %w", err)
	}
	defer rows.Close()

	reports := make([]models.FieldReport, 0)
	for rows.Next() {
		fr, err := scanFieldReport(rows)
		if err != nil {
			return nil, fmt.Errorf("ler RDO: %w", err)
		}
		reports = append(reports, fr)
	}
	return reports, rows.Err()
}

// GetFieldReportByID retorna o RDO completo com OS, equipes, atividades, ocorrências e checklist.
func (r *Repository) GetFieldReportByID(id string) (models.FieldReport, error) {
	fr, err := scanFieldReport(r.db.QueryRow(fieldReportSelect+` WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return fr, ErrFieldReportNotFound
	}
	if err != nil {
		return fr, fmt.Errorf("buscar RDO: %w", err)
	}
	if err := r.loadFieldReportRelations(&fr); err != nil {
		return fr, err
	}
	return fr, nil
}
