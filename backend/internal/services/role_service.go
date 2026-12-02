package services

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
)

// RoleService concentra as regras de negócio do gerenciador de papéis e permissões.
type RoleService struct {
	repo *repositories.Repository
}

// NewRoleService cria o serviço de papéis usando o repositório compartilhado.
func NewRoleService(repo *repositories.Repository) *RoleService {
	return &RoleService{repo: repo}
}

func normalizeRoleName(raw string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(raw))
	if name == "" {
		return "", validationError("nome do papel é obrigatório")
	}
	if len(name) < 2 || len(name) > 40 {
		return "", validationError("nome do papel deve ter entre 2 e 40 caracteres")
	}
	for _, ch := range name {
		valid := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-' || ch == ' '
		if !valid {
			return "", validationError("nome do papel aceita apenas letras, números, espaços, hífen e sublinhado")
		}
	}
	return name, nil
}

func normalizePermissions(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	clean := make([]string, 0, len(raw))
	for _, code := range raw {
		c := strings.ToLower(strings.TrimSpace(code))
		if c == "" {
			continue
		}
		if _, exists := seen[c]; exists {
			continue
		}
		seen[c] = struct{}{}
		clean = append(clean, c)
	}
	slices.Sort(clean)
	return clean
}

// ListPermissions devolve o catálogo completo de permissões disponíveis.
func (s *RoleService) ListPermissions() ([]models.Permission, error) {
	return s.repo.ListPermissions()
}

// List devolve todos os papéis com permissões e contagem de usuários ativos.
func (s *RoleService) List() ([]models.Role, error) {
	return s.repo.ListRoles()
}

// GetByID busca um papel pelo identificador.
func (s *RoleService) GetByID(id string) (models.Role, error) {
	return s.repo.GetRoleByID(id)
}

// Create cria um novo papel customizado com as permissões selecionadas.
func (s *RoleService) Create(actorID string, in models.RoleInput) (models.Role, error) {
	name, err := normalizeRoleName(in.Name)
	if err != nil {
		return models.Role{}, err
	}
	if name == "admin" {
		return models.Role{}, forbiddenError("o nome 'admin' é reservado ao papel mestre")
	}
	role := models.Role{
		ID:          uuid.NewString(),
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		Permissions: normalizePermissions(in.Permissions),
	}
	return s.repo.CreateRole(actorID, role)
}

// Update edita um papel existente e suas permissões, protegendo o papel mestre admin.
func (s *RoleService) Update(actorID, id string, in models.RoleInput) (models.Role, error) {
	existing, err := s.repo.GetRoleByID(id)
	if err != nil {
		return models.Role{}, err
	}

	name, err := normalizeRoleName(in.Name)
	if err != nil {
		return models.Role{}, err
	}
	perms := normalizePermissions(in.Permissions)

	if strings.EqualFold(existing.Name, "admin") {
		if name != "admin" {
			return models.Role{}, forbiddenError("não é permitido renomear o papel mestre admin")
		}
		if !slices.Contains(perms, "users.manage") || !slices.Contains(perms, "roles.manage") {
			return models.Role{}, forbiddenError("o papel mestre admin deve manter users.manage e roles.manage")
		}
	}

	next := models.Role{
		ID:          existing.ID,
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		Permissions: perms,
	}
	return s.repo.UpdateRole(actorID, existing, next)
}

// Delete remove um papel customizado, bloqueando exclusão do papel mestre admin.
func (s *RoleService) Delete(actorID, id string) error {
	existing, err := s.repo.GetRoleByID(id)
	if err != nil {
		return err
	}
	if strings.EqualFold(existing.Name, "admin") {
		return forbiddenError("não é permitido excluir o papel mestre admin")
	}
	return s.repo.DeleteRole(actorID, existing)
}
