package repositories

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func replaceFieldReportRelations(tx *sql.Tx, actorID string, fr *models.FieldReport, nowStr string) error {
	if fr.WorkOrders != nil {
		if _, err := tx.Exec(`DELETE FROM field_report_work_orders WHERE field_report_id = ?`, fr.ID); err != nil {
			return err
		}
		for _, wo := range fr.WorkOrders {
			if _, err := tx.Exec(
				`INSERT INTO field_report_work_orders (id, field_report_id, project_id, work_order_id, notes, created_at)
				 VALUES (?, ?, ?, ?, ?, ?)`,
				uuid.NewString(), fr.ID, fr.ProjectID, wo.WorkOrderID, nullableStr(wo.Notes), nowStr,
			); err != nil {
				return fmt.Errorf("vincular OS %s ao RDO: %w", wo.WorkOrderID, classifyFieldReportWriteErr(err))
			}
		}
	}

	if fr.Teams != nil {
		if _, err := tx.Exec(`DELETE FROM field_report_workers WHERE field_report_id = ?`, fr.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM field_report_teams WHERE field_report_id = ?`, fr.ID); err != nil {
			return err
		}
		for _, t := range fr.Teams {
			mode := t.WorkforceMode
			if mode == "" {
				mode = "aggregate"
			}
			if _, err := tx.Exec(
				`INSERT INTO field_report_teams (
					id, field_report_id, team_id, workforce_mode, workers_count,
					shift_start, shift_end, hours_worked, notes, created_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid.NewString(), fr.ID, t.TeamID, mode, t.WorkersCount,
				nullableStr(t.ShiftStart), nullableStr(t.ShiftEnd), t.HoursWorked, nullableStr(t.Notes), nowStr,
			); err != nil {
				return fmt.Errorf("vincular equipe %s ao RDO: %w", t.TeamID, classifyFieldReportWriteErr(err))
			}
		}
	}

	if fr.Activities != nil {
		if _, err := tx.Exec(`DELETE FROM field_report_activities WHERE field_report_id = ?`, fr.ID); err != nil {
			return err
		}
		for idx, act := range fr.Activities {
			seq := act.ExecutionSequence
			if seq <= 0 {
				seq = idx + 1
			}
			if _, err := tx.Exec(
				`INSERT INTO field_report_activities (
					id, field_report_id, activity_id, team_id, execution_sequence,
					actual_progress, hours_worked, status, notes, non_completion_reason, created_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid.NewString(), fr.ID, act.ActivityID, act.TeamID, seq,
				act.ActualProgress, act.HoursWorked, act.Status,
				nullableStr(act.Notes), nullableStr(act.NonCompletionReason), nowStr,
			); err != nil {
				return fmt.Errorf("vincular atividade %s ao RDO: %w", act.ActivityID, classifyFieldReportWriteErr(err))
			}
		}
	}

	if fr.Occurrences != nil {
		if _, err := tx.Exec(`DELETE FROM occurrences WHERE field_report_id = ?`, fr.ID); err != nil {
			return err
		}
		for _, occ := range fr.Occurrences {
			status := occ.Status
			if status == "" {
				status = "open"
			}
			occurredAt := occ.OccurredAt
			if occurredAt == "" {
				occurredAt = nowStr
			}
			if _, err := tx.Exec(
				`INSERT INTO occurrences (
					id, project_id, field_report_id, work_order_id, activity_id, reported_by_user_id,
					title, description, occurrence_type, severity, status, occurred_at, created_at, updated_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				uuid.NewString(), fr.ProjectID, fr.ID, occ.WorkOrderID, occ.ActivityID, nullableStr(actorID),
				occ.Title, occ.Description, occ.OccurrenceType, occ.Severity, status, occurredAt, nowStr, nowStr,
			); err != nil {
				return fmt.Errorf("gravar ocorrência do RDO: %w", classifyFieldReportWriteErr(err))
			}
		}
	}

	if fr.Checklist != nil && fr.Checklist.TemplateID != "" {
		if err := replaceFieldReportChecklist(tx, actorID, fr.ID, fr.Checklist, nowStr); err != nil {
			return err
		}
	}
	return nil
}

func replaceFieldReportChecklist(tx *sql.Tx, actorID, reportID string, chk *models.FieldReportChecklist, nowStr string) error {
	if _, err := tx.Exec(`
		DELETE FROM field_report_checklist_answers
		WHERE field_report_checklist_id IN (SELECT id FROM field_report_checklists WHERE field_report_id = ?)
	`, reportID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM field_report_checklists WHERE field_report_id = ?`, reportID); err != nil {
		return err
	}

	var tplVersion int
	if err := tx.QueryRow(`SELECT version FROM checklist_templates WHERE id = ?`, chk.TemplateID).Scan(&tplVersion); err != nil {
		return fmt.Errorf("consultar template de checklist: %w", classifyFieldReportWriteErr(err))
	}

	chkID := uuid.NewString()
	status := "completed"
	for _, ans := range chk.Answers {
		if ans.Answer == "not_checked" {
			status = "pending"
			break
		}
	}
	if _, err := tx.Exec(
		`INSERT INTO field_report_checklists (id, field_report_id, template_id, template_version, status, completed_by_user_id, completed_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		chkID, reportID, chk.TemplateID, tplVersion, status, nullableStr(actorID), nowStr, nowStr,
	); err != nil {
		return fmt.Errorf("gravar checklist do RDO: %w", classifyFieldReportWriteErr(err))
	}

	for _, ans := range chk.Answers {
		if _, err := tx.Exec(
			`INSERT INTO field_report_checklist_answers (
				id, field_report_checklist_id, checklist_item_id, answer, notes,
				answered_by_user_id, answered_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			uuid.NewString(), chkID, ans.ChecklistItemID, ans.Answer, nullableStr(ans.Notes),
			nullableStr(actorID), nowStr, nowStr, nowStr,
		); err != nil {
			return fmt.Errorf("gravar resposta de checklist: %w", classifyFieldReportWriteErr(err))
		}
	}
	return nil
}
