package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// UpsertFieldReport cria ou atualiza o RDO e suas relações em transação única com trava otimista.
func (r *Repository) UpsertFieldReport(actorID string, report models.FieldReport) (models.FieldReport, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return report, fmt.Errorf("iniciar transação de RDO: %w", err)
	}
	defer tx.Rollback()

	now, nowStr := formatUTCNow()
	if report.Status == "" {
		report.Status = "draft"
	}

	var currentVersion int
	var currentStatus, createdAtStr string
	var existingSubmittedAt, existingApprovedAt sql.NullString
	err = tx.QueryRow(
		"SELECT version, status, created_at, submitted_at, approved_at FROM field_reports WHERE id = ?",
		report.ID,
	).Scan(&currentVersion, &currentStatus, &createdAtStr, &existingSubmittedAt, &existingApprovedAt)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		report.Version = 1
		report.CreatedAt, report.UpdatedAt = now, now
		if actorID != "" {
			report.CreatedByUserID = &actorID
		}
		if report.Status == "submitted" {
			report.SubmittedAt = &nowStr
		}
		if report.Status == "approved" {
			report.ApprovedAt = &nowStr
		}
		_, err = tx.Exec(
			`INSERT INTO field_reports (
				id, project_id, report_number, report_date, area, weather_condition, weather_notes,
				shift_start, shift_end, general_notes, next_shift_instructions, machine_condition,
				status, version, payload, created_by_user_id, submitted_at, approved_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			report.ID, report.ProjectID, report.ReportNumber, report.ReportDate,
			nullableStr(report.Area), nullableStr(report.WeatherCondition), nullableStr(report.WeatherNotes),
			nullableStr(report.ShiftStart), nullableStr(report.ShiftEnd), nullableStr(report.GeneralNotes),
			nullableStr(report.NextShiftInstructions), nullableStr(report.MachineCondition),
			report.Status, report.Version, report.Payload, nullableStr(actorID),
			report.SubmittedAt, report.ApprovedAt, nowStr, nowStr,
		)
		if err != nil {
			return report, fmt.Errorf("inserir RDO: %w", classifyFieldReportWriteErr(err))
		}
	case err != nil:
		return report, fmt.Errorf("consultar RDO: %w", err)
	default:
		if currentStatus == "approved" || currentStatus == "closed" {
			return report, ErrFieldReportLocked
		}
		if report.Version != currentVersion {
			return report, fmt.Errorf("%w: esperado %d, recebido %d", ErrVersionConflict, currentVersion, report.Version)
		}
		if report.CreatedAt, err = parseTime(createdAtStr); err != nil {
			return report, err
		}
		if existingSubmittedAt.Valid {
			s := existingSubmittedAt.String
			report.SubmittedAt = &s
		}
		if report.Status == "submitted" && report.SubmittedAt == nil {
			report.SubmittedAt = &nowStr
		}
		if existingApprovedAt.Valid {
			a := existingApprovedAt.String
			report.ApprovedAt = &a
		}
		if report.Status == "approved" && report.ApprovedAt == nil {
			report.ApprovedAt = &nowStr
		}
		nextVersion := currentVersion + 1
		report.UpdatedAt = now
		res, err := tx.Exec(
			`UPDATE field_reports SET
				report_number = ?, report_date = ?, area = ?, weather_condition = ?, weather_notes = ?,
				shift_start = ?, shift_end = ?, general_notes = ?, next_shift_instructions = ?,
				machine_condition = ?, status = ?, version = ?, payload = ?,
				submitted_at = ?, approved_at = ?, updated_at = ?
			WHERE id = ? AND version = ?`,
			report.ReportNumber, report.ReportDate, nullableStr(report.Area), nullableStr(report.WeatherCondition),
			nullableStr(report.WeatherNotes), nullableStr(report.ShiftStart), nullableStr(report.ShiftEnd),
			nullableStr(report.GeneralNotes), nullableStr(report.NextShiftInstructions),
			nullableStr(report.MachineCondition), report.Status, nextVersion, report.Payload,
			report.SubmittedAt, report.ApprovedAt, nowStr, report.ID, currentVersion,
		)
		if err != nil {
			return report, fmt.Errorf("atualizar RDO: %w", classifyFieldReportWriteErr(err))
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return report, ErrVersionConflict
		}
		report.Version = nextVersion
	}

	if err := replaceFieldReportRelations(tx, actorID, &report, nowStr); err != nil {
		return report, err
	}
	if report.Status == "submitted" || report.Status == "approved" {
		if err := syncActivitiesProgressFromReport(tx, report.ID, nowStr); err != nil {
			return report, err
		}
	}
	if err := tx.Commit(); err != nil {
		return report, fmt.Errorf("confirmar RDO: %w", err)
	}
	return r.GetFieldReportByID(report.ID)
}
