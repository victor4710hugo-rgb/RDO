package database

import (
	"database/sql"
	"fmt"
	"time"
)

func seedSupportCatalog(db *sql.DB) error {
	if err := seedTeams(db); err != nil {
		return err
	}
	return seedSafetyChecklist(db)
}

func seedTeams(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM teams").Scan(&count); err != nil {
		return fmt.Errorf("consultar seed de equipes: %w", err)
	}
	if count > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	const orgID = "org-001"

	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO organizations (id, name, organization_type, status, created_at, updated_at)
		 VALUES (?, ?, 'internal', 'active', ?, ?)`,
		orgID, "Operação Própria RDO", now, now,
	); err != nil {
		return fmt.Errorf("inserir organização padrão: %w", err)
	}

	teams := []struct {
		id   string
		name string
		desc string
	}{
		{"team-001", "Equipe Elétrica A", "Montagem de eletrocalhas e painéis"},
		{"team-002", "Equipe Mecânica B", "Estruturas metálicas e tubulações"},
	}
	for _, t := range teams {
		if _, err := tx.Exec(
			`INSERT INTO teams (id, organization_id, name, team_type, description, status, created_at, updated_at)
			 VALUES (?, ?, ?, 'internal', ?, 'active', ?, ?)`,
			t.id, orgID, t.name, t.desc, now, now,
		); err != nil {
			return fmt.Errorf("inserir equipe %s: %w", t.id, err)
		}
	}

	return tx.Commit()
}

func seedSafetyChecklist(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM checklist_templates").Scan(&count); err != nil {
		return fmt.Errorf("consultar seed de checklists: %w", err)
	}
	if count > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	const templateID = "chk-tpl-safety-v1"

	if _, err := tx.Exec(
		`INSERT INTO checklist_templates (id, name, description, category, version, status, created_at, updated_at)
		 VALUES (?, ?, ?, 'safety', 1, 'active', ?, ?)`,
		templateID, "Checklist de Segurança Diário", "Verificações obrigatórias de SMS antes do turno", now, now,
	); err != nil {
		return fmt.Errorf("inserir template de checklist: %w", err)
	}

	items := []struct {
		id       string
		desc     string
		critical int
	}{
		{"chk-item-1", "DDS (Diálogo Diário de Segurança) realizado", 1},
		{"chk-item-2", "EPIs obrigatórios conferidos para toda a equipe", 1},
		{"chk-item-3", "Permissão de Trabalho (PT) emitida e válida", 1},
		{"chk-item-4", "Área de trabalho isolada e sinalizada", 1},
		{"chk-item-5", "Ferramentas e equipamentos inspecionados", 0},
		{"chk-item-6", "Riscos elétricos/altura/espaço confinado controlados", 1},
		{"chk-item-7", "Frente de trabalho limpa e organizada", 0},
	}

	for idx, it := range items {
		if _, err := tx.Exec(
			`INSERT INTO checklist_items (id, template_id, description, sequence, is_critical, required, created_at)
			 VALUES (?, ?, ?, ?, ?, 1, ?)`,
			it.id, templateID, it.desc, idx+1, it.critical, now,
		); err != nil {
			return fmt.Errorf("inserir item %s: %w", it.id, err)
		}
	}

	return tx.Commit()
}
