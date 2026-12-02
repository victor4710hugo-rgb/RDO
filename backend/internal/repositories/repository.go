package repositories

import (
	"database/sql"
	"time"
)

// Repository é o único ponto de acesso ao SQLite. Os métodos ficam
// divididos por domínio em project_repo.go, os_repo.go, activity_repo.go,
// rdo_repo.go e user_repo.go.
type Repository struct {
	db *sql.DB
}

// New cria o repositório sobre a conexão já aberta.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// parseTime converte timestamps RFC3339 ou SQLite datetime('now') gravados no banco.
func parseTime(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02 15:04:05", value)
}
