package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func insertAssignmentAuditTx(tx *sql.Tx, actorID, entityID, action string, oldValues *string, newValues, now string) error {
	var oldArg any
	if oldValues != nil {
		oldArg = *oldValues
	}
	_, err := tx.Exec(`
		INSERT INTO audit_logs (id, user_id, entity_type, entity_id, action, old_values, new_values, created_at)
		VALUES (?, ?, 'assignment', ?, ?, ?, ?, ?)
	`, uuid.NewString(), nullableString(actorID), entityID, action, oldArg, newValues, now)
	if err != nil {
		return fmt.Errorf("registrar auditoria de alocação: %w", err)
	}
	return nil
}

func notifyIfOrphanLeadershipTx(tx *sql.Tx, targetType, targetID, now string) error {
	var activeLeaders int
	var label string
	if targetType == "work_order" {
		var status, number, title string
		err := tx.QueryRow(
			`SELECT status, number, title FROM work_orders WHERE id = ?`, targetID,
		).Scan(&status, &number, &title)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkOrderNotFound
		}
		if err != nil {
			return fmt.Errorf("consultar OS para alerta de liderança: %w", err)
		}
		if status == "completed" || status == "cancelled" {
			return nil
		}
		label = fmt.Sprintf("OS %s (%s)", number, title)
		err = tx.QueryRow(`
			SELECT COUNT(*) FROM work_order_assignments
			WHERE work_order_id = ? AND assignment_role IN ('leader','co_leader')
				AND (start_date IS NULL OR start_date <= date('now'))
				AND (end_date IS NULL OR end_date >= date('now'))
		`, targetID).Scan(&activeLeaders)
		if err != nil {
			return fmt.Errorf("contar liderança vigente da OS: %w", err)
		}
	} else {
		var status, title, woID string
		err := tx.QueryRow(
			`SELECT status, title, work_order_id FROM activities WHERE id = ?`, targetID,
		).Scan(&status, &title, &woID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityNotFound
		}
		if err != nil {
			return fmt.Errorf("consultar atividade para alerta de liderança: %w", err)
		}
		if status == "done" || status == "cancelled" {
			return nil
		}
		label = fmt.Sprintf("Atividade '%s'", title)
		err = tx.QueryRow(`
			SELECT (
				SELECT COUNT(*) FROM activity_assignments
				WHERE activity_id = ? AND assignment_role IN ('leader','co_leader')
					AND (start_date IS NULL OR start_date <= date('now'))
					AND (end_date IS NULL OR end_date >= date('now'))
			) + (
				SELECT COUNT(*) FROM work_order_assignments
				WHERE work_order_id = ? AND assignment_role IN ('leader','co_leader')
					AND (start_date IS NULL OR start_date <= date('now'))
					AND (end_date IS NULL OR end_date >= date('now'))
			)
		`, targetID, woID).Scan(&activeLeaders)
		if err != nil {
			return fmt.Errorf("contar liderança vigente da atividade: %w", err)
		}
	}
	if activeLeaders > 0 {
		return nil
	}

	rows, err := tx.Query(`
		SELECT DISTINCT u.id
		FROM users u
		JOIN user_roles ur ON ur.user_id = u.id
		JOIN roles ro ON ro.id = ur.role_id
		WHERE u.deleted_at IS NULL AND u.status = 'active'
			AND LOWER(ro.name) IN ('admin','gerente')
	`)
	if err != nil {
		return fmt.Errorf("buscar gerência para alerta de liderança: %w", err)
	}
	var recipients []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			rows.Close()
			return fmt.Errorf("ler destinatário do alerta: %w", err)
		}
		recipients = append(recipients, uid)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("ler destinatários do alerta: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("fechar consulta de destinatários: %w", err)
	}

	for _, uid := range recipients {
		_, err := tx.Exec(`
			INSERT INTO notifications (id, user_id, notification_type, title, message, entity_type, entity_id, created_at)
			VALUES (?, ?, 'orphan_leadership', ?, ?, ?, ?, ?)
		`,
			uuid.NewString(),
			uid,
			"Frente sem liderança ativa",
			fmt.Sprintf("%s ficou sem líder ou colíder vigente após encerramento de vínculo.", label),
			targetType,
			targetID,
			now,
		)
		if err != nil {
			return fmt.Errorf("inserir notificação de liderança órfã: %w", err)
		}
	}
	return nil
}
