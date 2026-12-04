package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var ErrActivityProjectMismatch = errors.New("atividade informada não pertence ao projeto do RDO")

// ============================================================================
// VALIDAÇÃO DE ESCOPO E TOLERÂNCIA OFFLINE DO RDO (`report_date`)
// ============================================================================

// ValidateWorkerReportScope garante no backend que usuários operacionais só apontem RDO
// em atividades vigentes no seu escopo na `reportDate` informada e nunca em tarefas `done`/`cancelled`.
func (r *Repository) ValidateWorkerReportScope(actorID, projectID, reportDate string, activityIDs []string) error {
	if strings.TrimSpace(actorID) == "" {
		return ErrActivityOutOfScope
	}

	for _, rawActID := range activityIDs {
		actID := strings.TrimSpace(rawActID)
		if actID == "" {
			continue
		}
		var status, activityProjectID string
		err := r.db.QueryRow(`
			SELECT a.status, wo.project_id
			FROM activities a
			JOIN work_orders wo ON wo.id = a.work_order_id
			WHERE a.id = ? AND a.deleted_at IS NULL AND wo.deleted_at IS NULL
		`, actID).Scan(&status, &activityProjectID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityNotFound
		}
		if err != nil {
			return fmt.Errorf("consultar atividade do RDO: %w", err)
		}
		if activityProjectID != projectID {
			return ErrActivityProjectMismatch
		}
		if status == "done" || status == "cancelled" {
			return ErrTargetClosedForUpdates
		}
	}

	var isGlobal int
	if err := r.db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN roles ro ON ro.id = ur.role_id
			WHERE ur.user_id = ? AND LOWER(ro.name) IN ('admin','gerente')
		)
	`, actorID).Scan(&isGlobal); err != nil {
		return fmt.Errorf("verificar papel global no RDO: %w", err)
	}
	if isGlobal == 1 {
		return nil
	}

	// Quando o RDO ainda não lista atividades específicas, exige ao menos vínculo ativo no projeto.
	if len(activityIDs) == 0 {
		var hasProjectScope int
		q := `
			SELECT EXISTS (
				SELECT 1 FROM work_orders wo
				JOIN work_order_assignments wa ON wa.work_order_id = wo.id
				WHERE wo.project_id = ? AND wo.deleted_at IS NULL
					AND ` + workerAssignmentIdentityMatch("wa", "?") + `
					AND ` + workerAssignmentActiveWindow("wa", "?") + `
				UNION ALL
				SELECT 1 FROM work_orders wo
				JOIN activities a ON a.work_order_id = wo.id
				JOIN activity_assignments aa ON aa.activity_id = a.id
				WHERE wo.project_id = ? AND wo.deleted_at IS NULL AND a.deleted_at IS NULL
					AND ` + workerAssignmentIdentityMatch("aa", "?") + `
					AND ` + workerAssignmentActiveWindow("aa", "?") + `
			)
		`
		args := []any{projectID}
		args = append(args, workerAssignmentArgs(actorID)...)
		args = append(args, reportDate, reportDate, reportDate, reportDate, projectID)
		args = append(args, workerAssignmentArgs(actorID)...)
		args = append(args, reportDate, reportDate, reportDate, reportDate)
		if err := r.db.QueryRow(q, args...).Scan(&hasProjectScope); err != nil {
			return fmt.Errorf("validar escopo do projeto no RDO: %w", err)
		}
		if hasProjectScope == 0 {
			return ErrActivityOutOfScope
		}
		return nil
	}

	for _, actID := range activityIDs {
		actID = strings.TrimSpace(actID)
		if actID == "" {
			continue
		}
		var allowed int
		q := `
			SELECT EXISTS (
				SELECT 1 FROM activity_assignments aa
				WHERE aa.activity_id = ?
					AND ` + workerAssignmentIdentityMatch("aa", "?") + `
					AND ` + workerAssignmentActiveWindow("aa", "?") + `
				UNION ALL
				SELECT 1 FROM work_order_assignments wa
				JOIN activities a ON a.work_order_id = wa.work_order_id
				WHERE a.id = ?
					AND wa.assignment_role IN ('leader','co_leader')
					AND ` + workerAssignmentIdentityMatch("wa", "?") + `
					AND ` + workerAssignmentActiveWindow("wa", "?") + `
			)
		`
		args := []any{actID}
		args = append(args, workerAssignmentArgs(actorID)...)
		args = append(args, reportDate, reportDate, reportDate, reportDate, actID)
		args = append(args, workerAssignmentArgs(actorID)...)
		args = append(args, reportDate, reportDate, reportDate, reportDate)
		if err := r.db.QueryRow(q, args...).Scan(&allowed); err != nil {
			return fmt.Errorf("validar escopo da atividade no RDO: %w", err)
		}
		if allowed == 0 {
			return ErrActivityOutOfScope
		}
	}
	return nil
}
