package repositories

import (
	"fmt"
	"math"
	"strings"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func roundRatio(value float64) float64 {
	return math.Round(value*10) / 10
}

func setHealthRatio(out *models.EntityHealthRatio, total, delayed, blocked int) {
	if total == 0 {
		return
	}
	out.DelayedPct = roundRatio(float64(delayed) * 100 / float64(total))
	out.BlockedPct = roundRatio(float64(blocked) * 100 / float64(total))
	out.OnSchedulePct = roundRatio(float64(total-delayed-blocked) * 100 / float64(total))
}

// GetDashboardHealthRatios retorna percentuais globais e contadores do escopo do usuário.
func (r *Repository) GetDashboardHealthRatios(userID, role string) (models.HealthRatiosResponse, error) {
	var out models.HealthRatiosResponse

	var total, delayed int
	if err := r.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN status <> 'completed'
		           AND end_date IS NOT NULL AND end_date <> '' AND end_date < date('now')
		           THEN 1 ELSE 0 END), 0)
		FROM projects
		WHERE deleted_at IS NULL AND status <> 'cancelled'
	`).Scan(&total, &delayed); err != nil {
		return out, fmt.Errorf("calcular indicadores de projetos: %w", err)
	}
	setHealthRatio(&out.Projects, total, delayed, 0)

	var blocked int
	if err := r.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN status NOT IN ('completed','blocked')
		           AND planned_end_date IS NOT NULL AND planned_end_date <> ''
		           AND planned_end_date < date('now') THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN status = 'blocked' THEN 1 ELSE 0 END), 0)
		FROM work_orders
		WHERE deleted_at IS NULL AND status <> 'cancelled'
	`).Scan(&total, &delayed, &blocked); err != nil {
		return out, fmt.Errorf("calcular indicadores de OS: %w", err)
	}
	setHealthRatio(&out.WorkOrders, total, delayed, blocked)

	const delayedActivity = `((planned_end_date IS NOT NULL AND planned_end_date <> ''
		AND planned_end_date < date('now')) OR actual_progress < planned_progress)`
	if err := r.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN status NOT IN ('done','blocked') AND `+delayedActivity+`
		           THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN status = 'blocked' THEN 1 ELSE 0 END), 0)
		FROM activities
		WHERE deleted_at IS NULL AND status <> 'cancelled'
	`).Scan(&total, &delayed, &blocked); err != nil {
		return out, fmt.Errorf("calcular indicadores de atividades: %w", err)
	}
	setHealthRatio(&out.Activities, total, delayed, blocked)

	const personalDelay = `((a.planned_end_date IS NOT NULL AND a.planned_end_date <> ''
		AND a.planned_end_date < date('now')) OR a.actual_progress < a.planned_progress)`
	if isGlobalDashboardRole(role) {
		if err := r.db.QueryRow(`
			SELECT
				COALESCE(SUM(CASE WHEN status NOT IN ('done','cancelled') THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status NOT IN ('done','cancelled') AND `+personalDelay+` THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END), 0)
			FROM activities a WHERE a.deleted_at IS NULL
		`).Scan(&out.MyScope.ActiveCount, &out.MyScope.DelayedCount, &out.MyScope.CompletedHistoryCount); err != nil {
			return out, fmt.Errorf("calcular escopo gerencial: %w", err)
		}
		return out, nil
	}

	query := `
		SELECT
			COALESCE(SUM(CASE WHEN a.status NOT IN ('done','cancelled')
				AND active_scope = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN a.status NOT IN ('done','cancelled')
				AND active_scope = 1 AND ` + personalDelay + ` THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN a.status = 'done' AND history_scope = 1 THEN 1 ELSE 0 END), 0)
		FROM (
			SELECT a.status, a.planned_end_date, a.planned_progress, a.actual_progress,
			       CASE WHEN ` + workerActivityVisibleScope("a", true) + ` THEN 1 ELSE 0 END AS active_scope,
			       CASE WHEN ` + workerActivityVisibleScope("a", false) + ` THEN 1 ELSE 0 END AS history_scope
			FROM activities a WHERE a.deleted_at IS NULL
		) a
	`
	args := append(workerActivityVisibleArgs(userID), workerActivityVisibleArgs(userID)...)
	if err := r.db.QueryRow(query, args...).Scan(
		&out.MyScope.ActiveCount, &out.MyScope.DelayedCount, &out.MyScope.CompletedHistoryCount,
	); err != nil {
		return out, fmt.Errorf("calcular escopo operacional do usuário: %w", err)
	}
	return out, nil
}

func isGlobalDashboardRole(role string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	return role == "admin" || role == "gerente"
}
