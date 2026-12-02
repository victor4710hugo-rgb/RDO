package repositories

import (
	"database/sql"
	"errors"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func (r *Repository) loadFieldReportRelations(fr *models.FieldReport) error {
	if err := r.loadReportWorkOrders(fr); err != nil {
		return err
	}
	if err := r.loadReportTeams(fr); err != nil {
		return err
	}
	if err := r.loadReportActivities(fr); err != nil {
		return err
	}
	if err := r.loadReportOccurrences(fr); err != nil {
		return err
	}
	return r.loadReportChecklist(fr)
}

func (r *Repository) loadReportWorkOrders(fr *models.FieldReport) error {
	rows, err := r.db.Query(`
		SELECT frw.id, frw.work_order_id, wo.number, wo.title, COALESCE(frw.notes, '')
		FROM field_report_work_orders frw
		JOIN work_orders wo ON wo.id = frw.work_order_id
		WHERE frw.field_report_id = ?
		ORDER BY wo.number
	`, fr.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	list := make([]models.FieldReportWorkOrder, 0)
	for rows.Next() {
		var item models.FieldReportWorkOrder
		if err := rows.Scan(&item.ID, &item.WorkOrderID, &item.Number, &item.Title, &item.Notes); err != nil {
			return err
		}
		list = append(list, item)
	}
	fr.WorkOrders = list
	return rows.Err()
}

func (r *Repository) loadReportTeams(fr *models.FieldReport) error {
	rows, err := r.db.Query(`
		SELECT frt.id, frt.team_id, t.name, frt.workforce_mode, frt.workers_count,
		       COALESCE(frt.shift_start, ''), COALESCE(frt.shift_end, ''), frt.hours_worked, COALESCE(frt.notes, '')
		FROM field_report_teams frt
		JOIN teams t ON t.id = frt.team_id
		WHERE frt.field_report_id = ?
		ORDER BY t.name
	`, fr.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	list := make([]models.FieldReportTeam, 0)
	for rows.Next() {
		var item models.FieldReportTeam
		if err := rows.Scan(
			&item.ID, &item.TeamID, &item.TeamName, &item.WorkforceMode, &item.WorkersCount,
			&item.ShiftStart, &item.ShiftEnd, &item.HoursWorked, &item.Notes,
		); err != nil {
			return err
		}
		list = append(list, item)
	}
	fr.Teams = list
	return rows.Err()
}

func (r *Repository) loadReportActivities(fr *models.FieldReport) error {
	rows, err := r.db.Query(`
		SELECT fra.id, fra.activity_id, a.title, fra.team_id, fra.execution_sequence,
		       fra.actual_progress, fra.hours_worked, fra.status,
		       COALESCE(fra.notes, ''), COALESCE(fra.non_completion_reason, '')
		FROM field_report_activities fra
		JOIN activities a ON a.id = fra.activity_id
		WHERE fra.field_report_id = ?
		ORDER BY fra.execution_sequence, a.title
	`, fr.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	list := make([]models.FieldReportActivity, 0)
	for rows.Next() {
		var item models.FieldReportActivity
		if err := rows.Scan(
			&item.ID, &item.ActivityID, &item.ActivityTitle, &item.TeamID, &item.ExecutionSequence,
			&item.ActualProgress, &item.HoursWorked, &item.Status, &item.Notes, &item.NonCompletionReason,
		); err != nil {
			return err
		}
		list = append(list, item)
	}
	fr.Activities = list
	return rows.Err()
}

func (r *Repository) loadReportOccurrences(fr *models.FieldReport) error {
	rows, err := r.db.Query(`
		SELECT id, work_order_id, activity_id, title, description, occurrence_type, severity, status, occurred_at
		FROM occurrences
		WHERE field_report_id = ?
		ORDER BY occurred_at DESC
	`, fr.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	list := make([]models.FieldReportOccurrence, 0)
	for rows.Next() {
		var item models.FieldReportOccurrence
		if err := rows.Scan(
			&item.ID, &item.WorkOrderID, &item.ActivityID, &item.Title,
			&item.Description, &item.OccurrenceType, &item.Severity, &item.Status, &item.OccurredAt,
		); err != nil {
			return err
		}
		list = append(list, item)
	}
	fr.Occurrences = list
	return rows.Err()
}

func (r *Repository) loadReportChecklist(fr *models.FieldReport) error {
	var chk models.FieldReportChecklist
	err := r.db.QueryRow(`
		SELECT id, template_id, template_version, status
		FROM field_report_checklists
		WHERE field_report_id = ?
		ORDER BY created_at DESC LIMIT 1
	`, fr.ID).Scan(&chk.ID, &chk.TemplateID, &chk.TemplateVersion, &chk.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	rows, err := r.db.Query(`
		SELECT ans.checklist_item_id, ci.description, ans.answer, COALESCE(ans.notes, '')
		FROM field_report_checklist_answers ans
		JOIN checklist_items ci ON ci.id = ans.checklist_item_id
		WHERE ans.field_report_checklist_id = ?
		ORDER BY ci.sequence
	`, chk.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	chk.Answers = make([]models.FieldReportChecklistAnswer, 0)
	for rows.Next() {
		var ans models.FieldReportChecklistAnswer
		if err := rows.Scan(&ans.ChecklistItemID, &ans.Description, &ans.Answer, &ans.Notes); err != nil {
			return err
		}
		chk.Answers = append(chk.Answers, ans)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fr.Checklist = &chk
	return nil
}
