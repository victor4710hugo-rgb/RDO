package router_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRouterAuthAndRBAC valida rotas públicas, autenticação (401), RBAC (403/200) e proteção da própria conta.
func TestRouterAuthAndRBAC(t *testing.T) {
	mux, adminID, adminToken, gerenteToken := setupTestRouter(t)

	// Casos de teste orientados a tabela (requisições sem corpo JSON).
	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		wantStatus int
	}{
		{
			name:       "health publica sem token retorna 200",
			method:     http.MethodGet,
			path:       "/api/v1/health",
			wantStatus: http.StatusOK,
		},
		{
			name:       "users sem token retorna 401",
			method:     http.MethodGet,
			path:       "/api/v1/users",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "projects sem token retorna 401",
			method:     http.MethodGet,
			path:       "/api/v1/projects",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "sync push sem token retorna 401",
			method:     http.MethodPost,
			path:       "/api/v1/sync/push",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "users com token invalido retorna 401",
			method:     http.MethodGet,
			path:       "/api/v1/users",
			token:      "token-invalido",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "gerente em users retorna 403",
			method:     http.MethodGet,
			path:       "/api/v1/users",
			token:      gerenteToken,
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "gerente em projects retorna 200",
			method:     http.MethodGet,
			path:       "/api/v1/projects",
			token:      gerenteToken,
			wantStatus: http.StatusOK,
		},
		{
			name:       "admin em users retorna 200",
			method:     http.MethodGet,
			path:       "/api/v1/users",
			token:      adminToken,
			wantStatus: http.StatusOK,
		},
		{
			name:       "admin tentando excluir a si mesmo retorna 403",
			method:     http.MethodDelete,
			path:       "/api/v1/users/" + adminID,
			token:      adminToken,
			wantStatus: http.StatusForbidden,
		},
	}

	// Executa todos os casos da tabela adicionando Authorization: Bearer quando houver token.
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("esperado status %d, obtido %d (body: %s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}

	// Garante que o perfil gerente tem acesso às rotas de escrita operacional (writeOps).
	t.Run("gerente em sync push passa pela autorizacao RBAC", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/push", bytes.NewReader([]byte(`{}`)))
		req.Header.Set("Authorization", "Bearer "+gerenteToken)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
			t.Fatalf("gerente deveria ter acesso a /api/v1/sync/push, mas recebeu %d", rec.Code)
		}
	})

	// Garante que o admin é bloqueado (403) ao tentar rebaixar o próprio papel para gerente.
	t.Run("admin tentando rebaixar proprio papel retorna 403", func(t *testing.T) {
		body := []byte(`{"name":"Admin Teste","email":"admin@test.local","role":"gerente","status":"active"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+adminID, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("esperado status 403, obtido %d (body: %s)", rec.Code, rec.Body.String())
		}
	})

	// Garante que o admin continua podendo editar o próprio nome quando mantém o papel admin (200).
	t.Run("admin atualizando proprio nome mantendo papel retorna 200", func(t *testing.T) {
		body := []byte(`{"name":"Admin Atualizado","email":"admin@test.local","role":"admin","status":"active"}`)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+adminID, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("esperado status 200, obtido %d (body: %s)", rec.Code, rec.Body.String())
		}
	})
}
