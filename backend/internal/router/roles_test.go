package router_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func TestRoleManagerAccessAndMasterProtection(t *testing.T) {
	mux, _, adminToken, gerenteToken := setupTestRouter(t)

	// Sem token -> 401; gerente -> 403 em /roles e /permissions
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/roles", "", nil), http.StatusUnauthorized)
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/roles", gerenteToken, nil), http.StatusForbidden)
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/permissions", gerenteToken, nil), http.StatusForbidden)

	// Admin lista catálogo de permissões e papéis iniciais (gerente com rdo.approve)
	recPerms := doJSONReq(mux, http.MethodGet, "/api/v1/permissions", adminToken, nil)
	if recPerms.Code != http.StatusOK {
		t.Fatalf("GET /permissions: esperado 200, obtido %d", recPerms.Code)
	}
	var perms []models.Permission
	if err := json.Unmarshal(recPerms.Body.Bytes(), &perms); err != nil || len(perms) < 13 {
		t.Fatalf("esperado catálogo com >=13 permissões, obtido %d (err=%v)", len(perms), err)
	}

	recRoles := doJSONReq(mux, http.MethodGet, "/api/v1/roles", adminToken, nil)
	if recRoles.Code != http.StatusOK {
		t.Fatalf("GET /roles: esperado 200, obtido %d", recRoles.Code)
	}
	var roles []models.Role
	if err := json.Unmarshal(recRoles.Body.Bytes(), &roles); err != nil {
		t.Fatalf("decodificar papéis: %v", err)
	}
	var adminRole, gerenteRole models.Role
	for _, r := range roles {
		if r.Name == "admin" {
			adminRole = r
		}
		if r.Name == "gerente" {
			gerenteRole = r
		}
	}
	if !slices.Contains(gerenteRole.Permissions, "rdo.approve") {
		t.Fatalf("gerente deveria iniciar com permissão rdo.approve: %v", gerenteRole.Permissions)
	}

	// Proteções do papel mestre admin (renomear, remover roles.manage, excluir -> 403)
	renameAdmin := []byte(`{"name":"superadmin","description":"x","permissions":["users.manage","roles.manage"]}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPut, "/api/v1/roles/"+adminRole.ID, adminToken, renameAdmin), http.StatusForbidden)

	stripAdmin := []byte(`{"name":"admin","description":"x","permissions":["projects.read"]}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPut, "/api/v1/roles/"+adminRole.ID, adminToken, stripAdmin), http.StatusForbidden)

	assertJSONError(t, doJSONReq(mux, http.MethodDelete, "/api/v1/roles/"+adminRole.ID, adminToken, nil), http.StatusForbidden)
}

func TestDynamicRoleLifecycleAndLivePermissionRevocation(t *testing.T) {
	mux, adminToken := setupContractRouter(t)

	// Permissão desconhecida -> 400
	badPerm := []byte(`{"name":"encarregado","description":"Campo","permissions":["nao.existe"]}`)
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/roles", adminToken, badPerm), http.StatusBadRequest)

	// Cria papel customizado "encarregado" apenas com projects.read e rdo.read
	createRole := []byte(`{"name":"encarregado","description":"Operação de campo","permissions":["projects.read","rdo.read"]}`)
	recCreate := doJSONReq(mux, http.MethodPost, "/api/v1/roles", adminToken, createRole)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("POST /roles: esperado 201, obtido %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var customRole models.Role
	if err := json.Unmarshal(recCreate.Body.Bytes(), &customRole); err != nil {
		t.Fatalf("decodificar papel criado: %v", err)
	}

	// Nome duplicado -> 409
	assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/roles", adminToken, createRole), http.StatusConflict)

	// Cria usuário com o novo papel customizado e faz login
	createUser := []byte(`{"name":"Carlos Campo","email":"carlos@test.local","password":"password123","role":"encarregado"}`)
	recUser := doJSONReq(mux, http.MethodPost, "/api/v1/users", adminToken, createUser)
	if recUser.Code != http.StatusCreated {
		t.Fatalf("POST /users com papel customizado: esperado 201, obtido %d (%s)", recUser.Code, recUser.Body.String())
	}
	var user models.User
	if err := json.Unmarshal(recUser.Body.Bytes(), &user); err != nil {
		t.Fatalf("decodificar usuário: %v", err)
	}
	carlosToken := loginForToken(t, mux, "carlos@test.local", "password123")

	// Carlos acessa /projects (200), mas é bloqueado em /work-orders (403) e /roles (403)
	if r := doJSONReq(mux, http.MethodGet, "/api/v1/projects", carlosToken, nil); r.Code != http.StatusOK {
		t.Fatalf("encarregado em /projects: esperado 200, obtido %d", r.Code)
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/work-orders", carlosToken, nil), http.StatusForbidden)
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/roles", carlosToken, nil), http.StatusForbidden)

	// Admin remove projects.read do papel -> efeito imediato no token ativo de Carlos (403)
	updateRole := []byte(`{"name":"encarregado","description":"Somente RDO","permissions":["rdo.read"]}`)
	if r := doJSONReq(mux, http.MethodPut, "/api/v1/roles/"+customRole.ID, adminToken, updateRole); r.Code != http.StatusOK {
		t.Fatalf("PUT /roles: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/projects", carlosToken, nil), http.StatusForbidden)

	// Excluir papel em uso -> 409; após excluir o usuário -> 204
	assertJSONError(t, doJSONReq(mux, http.MethodDelete, "/api/v1/roles/"+customRole.ID, adminToken, nil), http.StatusConflict)
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/users/"+user.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("DELETE /users: esperado 204, obtido %d", r.Code)
	}
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/roles/"+customRole.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("DELETE /roles após desvinculação: esperado 204, obtido %d (%s)", r.Code, r.Body.String())
	}
}
