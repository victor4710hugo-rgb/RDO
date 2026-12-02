package models

import "time"

// Permission representa uma permissão granular cadastrada no sistema.
type Permission struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// Role representa um papel configurável e suas permissões associadas.
type Role struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	UsersCount  int       `json:"users_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// RoleInput é o corpo esperado em POST /api/v1/roles e PUT /api/v1/roles/{id}.
type RoleInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}
