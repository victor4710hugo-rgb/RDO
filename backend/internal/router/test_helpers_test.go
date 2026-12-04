package router_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/database"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/repositories"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/router"
	"github.com/victor4710hugo-rgb/RDO/backend/internal/services"
)

// setupTestRouter cria banco de teste, gerente/admin e tokens para os testes HTTP.
func setupTestRouter(t *testing.T) (*http.ServeMux, string, string, string) {
	mux, _, _, adminID, adminToken, managerToken := setupTestRouterWithDB(t)
	return mux, adminID, adminToken, managerToken
}

// setupTestRouterWithDB também devolve o banco isolado para testes de escopo.
func setupTestRouterWithDB(t *testing.T) (*http.ServeMux, *sql.DB, *repositories.Repository, string, string, string) {
	t.Helper()
	t.Setenv("JWT_SECRET", "segredo-de-teste-para-validacao-rbac")
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("obter diretório atual: %v", err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatalf("trocar para diretório temporário: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(originalDir) })

	db, err := database.Open()
	if err != nil {
		t.Fatalf("abrir banco de teste: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo := repositories.New(db)
	userService := services.NewUserService(repo)

	admin, err := userService.Create(models.CreateUserInput{
		Name: "Admin Teste", Email: "admin@test.local", Password: "password123", Role: "admin",
	})
	if err != nil {
		t.Fatalf("criar admin de teste: %v", err)
	}
	if _, err := userService.Create(models.CreateUserInput{
		Name: "Gerente Teste", Email: "gerente@test.local", Password: "password123", Role: "gerente",
	}); err != nil {
		t.Fatalf("criar gerente de teste: %v", err)
	}
	mux, err := router.New(repo)
	if err != nil {
		t.Fatalf("criar router: %v", err)
	}
	adminToken := loginForToken(t, mux, "admin@test.local", "password123")
	managerToken := loginForToken(t, mux, "gerente@test.local", "password123")
	return mux, db, repo, admin.ID, adminToken, managerToken
}

// loginForToken executa o endpoint de login em memória e retorna o JWT emitido.
func loginForToken(t *testing.T, mux *http.ServeMux, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login falhou para %s: status %d (%s)", email, rec.Code, rec.Body.String())
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Token == "" {
		t.Fatalf("token ausente na resposta de login para %s", email)
	}
	return response.Token
}
