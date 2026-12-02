package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// TransitionFieldReportStatus atualiza o status do RDO com trava otimista e auditoria em audit_logs.
func (r *Repository) TransitionFieldReportStatus(actorID, id string, expectedVersion int, nextStatus, reason string) (models.FieldReport, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return models.FieldReport{}, err
	}
	defer tx.Rollback()

	var currentVersion int
	var currentStatus string
	var submittedAt, approvedAt sql.NullString
	err = tx.QueryRow(
		`SELECT version, status, submitted_at, approved_at FROM field_reports WHERE id = ?`, id,
	).Scan(&currentVersion, &currentStatus, &submittedAt, &approvedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.FieldReport{}, ErrFieldReportNotFound
	}
	if err != nil {
		return models.FieldReport{}, err
	}
	if expectedVersion != currentVersion {
		return models.FieldReport{}, fmt.Errorf("%w: esperado %d, recebido %d", ErrVersionConflict, currentVersion, expectedVersion)
	}

	_, nowStr := formatUTCNow()
	var nextSub, nextApp any
	if submittedAt.Valid {
		nextSub = submittedAt.String
	}
	if approvedAt.Valid {
		nextApp = approvedAt.String
	}
	if nextStatus == "submitted" {
		nextSub = nowStr
	}
	if nextStatus == "approved" {
		nextApp = nowStr
	}

	res, err := tx.Exec(
		`UPDATE field_reports SET status = ?, version = ?, submitted_at = ?, approved_at = ?, updated_at = ?
		 WHERE id = ? AND version = ?`,
		nextStatus, currentVersion+1, nextSub, nextApp, nowStr, id, currentVersion,
	)
	if err != nil {
		return models.FieldReport{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return models.FieldReport{}, ErrVersionConflict
	}

	if nextStatus == "submitted" || nextStatus == "approved" {
		if err := syncActivitiesProgressFromReport(tx, id, nowStr); err != nil {
			return models.FieldReport{}, err
		}
	}

	action := "update"
	if nextStatus == "approved" {
		action = "approve"
	} else if nextStatus == "closed" {
		action = "close"
	}
	oldB, _ := json.Marshal(map[string]any{"status": currentStatus, "version": currentVersion})
	newB, _ := json.Marshal(map[string]any{"status": nextStatus, "version": currentVersion + 1, "reason": reason})
	if _, err := tx.Exec(
		`INSERT INTO audit_logs (id, user_id, entity_type, entity_id, action, old_values, new_values, created_at)
		 VALUES (?, ?, 'field_report', ?, ?, ?, ?, ?)`,
		uuid.NewString(), nullableStr(actorID), id, action, string(oldB), string(newB), nowStr,
	); err != nil {
		return models.FieldReport{}, fmt.Errorf("registrar auditoria do RDO: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return models.FieldReport{}, err
	}
	return r.GetFieldReportByID(id)
}

func syncActivitiesProgressFromReport(tx *sql.Tx, reportID, nowStr string) error {
	rows, err := tx.Query(
		`SELECT activity_id, actual_progress, status FROM field_report_activities WHERE field_report_id = ?`,
		reportID,
	)
	if err != nil {
		return err
	}
	type updateItem struct {
		id       string
		progress sql.NullFloat64
		status   string
	}
	var items []updateItem
	for rows.Next() {
		var it updateItem
		if err := rows.Scan(&it.id, &it.progress, &it.status); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()

	for _, it := range items {
		actStatus := "in_progress"
		switch {
		case it.status == "completed" || (it.progress.Valid && it.progress.Float64 >= 100):
			actStatus = "done"
		case it.status == "blocked":
			actStatus = "blocked"
		case it.status == "not_started":
			actStatus = "pending"
		}
		if it.progress.Valid {
			if _, err := tx.Exec(
				`UPDATE activities SET actual_progress = ?, status = ?, updated_at = ? WHERE id = ?`,
				it.progress.Float64, actStatus, nowStr, it.id,
			); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(
				`UPDATE activities SET status = ?, updated_at = ? WHERE id = ?`,
				actStatus, nowStr, it.id,
			); err != nil {
				return err
			}
		}
	}
	return nil
}
