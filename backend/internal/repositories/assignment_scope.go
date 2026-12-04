package repositories

import "fmt"

// workerAssignmentIdentityMatch identifica alocações que pertencem ao trabalhador ativo
// vinculado ao usuário (diretamente, via legado ou por equipe ativa na data de referência).
// Não aplica corte por `end_date` da alocação para permitir consultas de histórico imutável.
func workerAssignmentIdentityMatch(alias, refDateExpr string) string {
	return fmt.Sprintf(`(
        (%[1]s.worker_id IN (
            SELECT id FROM workers
            WHERE user_id = ? AND deleted_at IS NULL AND status = 'active'
        ))
        OR (
            %[1]s.user_id = ?
            AND EXISTS (
                SELECT 1 FROM workers
                WHERE user_id = ? AND deleted_at IS NULL AND status = 'active'
            )
        )
        OR %[1]s.team_id IN (
            SELECT tm.team_id
            FROM team_members tm
            JOIN workers w ON w.id = tm.worker_id
            WHERE w.user_id = ?
                AND w.deleted_at IS NULL
                AND w.status = 'active'
                AND tm.start_date <= %[2]s
                AND (tm.end_date IS NULL OR tm.end_date >= %[2]s)
        )
    )`, alias, refDateExpr)
}

// workerAssignmentActiveWindow restringe a alocação à janela vigente na data de referência.
// Quando `end_date` é nulo (ex.: colíder contínuo), permanece vigente até conclusão.
func workerAssignmentActiveWindow(alias, refDateExpr string) string {
	return fmt.Sprintf(`(
        (%[1]s.start_date IS NULL OR %[1]s.start_date <= %[2]s)
        AND (%[1]s.end_date IS NULL OR %[1]s.end_date >= %[2]s)
    )`, alias, refDateExpr)
}

// workerAssignmentScope combina correspondência de identidade + janela vigente hoje (`date('now')`).
func workerAssignmentScope(alias string) string {
	return workerAssignmentIdentityMatch(alias, "date('now')") +
		" AND " + workerAssignmentActiveWindow(alias, "date('now')")
}

// workerAssignmentArgs fornece os 4 parâmetros de `userID` consumidos por `workerAssignmentIdentityMatch`.
func workerAssignmentArgs(userID string) []any {
	return []any{userID, userID, userID, userID}
}

// workerActivityVisibleScope centraliza a visibilidade direta e a herdada por liderança da OS.
func workerActivityVisibleScope(actAlias string, activeOnly bool) string {
	activityScope := workerAssignmentIdentityMatch("aa", "date('now')")
	workOrderScope := workerAssignmentIdentityMatch("wa", "date('now')")
	if activeOnly {
		activityScope = workerAssignmentScope("aa")
		workOrderScope = workerAssignmentScope("wa")
	}
	return fmt.Sprintf(`(
		EXISTS (
			SELECT 1 FROM activity_assignments aa
			WHERE aa.activity_id = %[1]s.id AND %[2]s
		)
		OR EXISTS (
			SELECT 1 FROM work_order_assignments wa
			WHERE wa.work_order_id = %[1]s.work_order_id
				AND wa.assignment_role IN ('leader','co_leader')
				AND %[3]s
		)
	)`, actAlias, activityScope, workOrderScope)
}

func workerActivityVisibleArgs(userID string) []any {
	return append(workerAssignmentArgs(userID), workerAssignmentArgs(userID)...)
}
