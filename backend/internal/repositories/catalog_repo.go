package repositories

import (
	"fmt"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

// ListTeams retorna todas as equipes ativas ordenadas por nome.
func (r *Repository) ListTeams() ([]models.Team, error) {
	rows, err := r.db.Query(`
		SELECT id, name, team_type, COALESCE(description, ''), status
		FROM teams
		WHERE status = 'active'
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("listar equipes: %w", err)
	}
	defer rows.Close()

	teams := make([]models.Team, 0)
	for rows.Next() {
		var t models.Team
		if err := rows.Scan(&t.ID, &t.Name, &t.TeamType, &t.Description, &t.Status); err != nil {
			return nil, fmt.Errorf("ler equipe: %w", err)
		}
		teams = append(teams, t)
	}
	return teams, rows.Err()
}

// ListChecklistTemplates retorna os templates ativos de checklist com seus itens ordenados.
func (r *Repository) ListChecklistTemplates() ([]models.ChecklistTemplate, error) {
	rows, err := r.db.Query(`
		SELECT id, name, COALESCE(description, ''), category, version
		FROM checklist_templates
		WHERE status = 'active'
		ORDER BY category, name, version DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar templates de checklist: %w", err)
	}
	defer rows.Close()

	templates := make([]models.ChecklistTemplate, 0)
	for rows.Next() {
		var tpl models.ChecklistTemplate
		if err := rows.Scan(&tpl.ID, &tpl.Name, &tpl.Description, &tpl.Category, &tpl.Version); err != nil {
			return nil, fmt.Errorf("ler template de checklist: %w", err)
		}
		templates = append(templates, tpl)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range templates {
		items, err := r.listChecklistItems(templates[i].ID)
		if err != nil {
			return nil, err
		}
		templates[i].Items = items
	}
	return templates, nil
}

func (r *Repository) listChecklistItems(templateID string) ([]models.ChecklistItem, error) {
	rows, err := r.db.Query(`
		SELECT id, template_id, description, sequence, is_critical, required
		FROM checklist_items
		WHERE template_id = ?
		ORDER BY sequence
	`, templateID)
	if err != nil {
		return nil, fmt.Errorf("listar itens do checklist: %w", err)
	}
	defer rows.Close()

	items := make([]models.ChecklistItem, 0)
	for rows.Next() {
		var it models.ChecklistItem
		var crit, req int
		if err := rows.Scan(&it.ID, &it.TemplateID, &it.Description, &it.Sequence, &crit, &req); err != nil {
			return nil, fmt.Errorf("ler item do checklist: %w", err)
		}
		it.IsCritical = crit == 1
		it.Required = req == 1
		items = append(items, it)
	}
	return items, rows.Err()
}
