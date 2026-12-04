package repositories

import "fmt"

// workerAssignmentScope combina alocações diretas, legadas e por equipes ativas.
func workerAssignmentScope(alias string) string {
	return fmt.Sprintf(`(
		(%[1]s.worker_id IN (SELECT id FROM workers WHERE user_id = ?))
		OR (
			%[1]s.user_id = ?
			AND EXISTS (SELECT 1 FROM workers WHERE user_id = ?)
		)
		OR %[1]s.team_id IN (
			SELECT tm.team_id
			FROM team_members tm
			JOIN workers w ON w.id = tm.worker_id
			WHERE w.user_id = ?
				AND tm.start_date <= date('now')
				AND (tm.end_date IS NULL OR tm.end_date >= date('now'))
		)
	) AND (%[1]s.start_date IS NULL OR %[1]s.start_date <= date('now'))
		AND (%[1]s.end_date IS NULL OR %[1]s.end_date >= date('now'))`, alias)
}

// workerAssignmentArgs fornece os parâmetros de usuário usados pelo filtro de escopo.
func workerAssignmentArgs(userID string) []any {
	return []any{userID, userID, userID, userID}
}
