package router_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/victor4710hugo-rgb/RDO/backend/internal/models"
)

func doJSONReq(mux *http.ServeMux, method, path, token string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestSessionRevocationOnUserBlockAndDelete(t *testing.T) {
	mux, adminToken := setupContractRouter(t)

	// Cria gerente e gera token ativo
	createBody := []byte(`{"name":"Gerente Revog","email":"revog@test.local","password":"password123","role":"gerente"}`)
	rec := doJSONReq(mux, http.MethodPost, "/api/v1/users", adminToken, createBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar gerente: esperado 201, obtido %d (%s)", rec.Code, rec.Body.String())
	}
	var created models.User
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificar usuário criado: %v", err)
	}
	gerenteToken := loginForToken(t, mux, "revog@test.local", "password123")

	// Token funciona antes do bloqueio
	if r := doJSONReq(mux, http.MethodGet, "/api/v1/projects", gerenteToken, nil); r.Code != http.StatusOK {
		t.Fatalf("esperado 200 antes do bloqueio, obtido %d", r.Code)
	}

	// Admin bloqueia usuário -> token antigo deve ser revogado imediatamente (401)
	blockBody := []byte(`{"name":"Gerente Revog","email":"revog@test.local","role":"gerente","status":"blocked"}`)
	if r := doJSONReq(mux, http.MethodPut, "/api/v1/users/"+created.ID, adminToken, blockBody); r.Code != http.StatusOK {
		t.Fatalf("bloquear usuário: esperado 200, obtido %d (%s)", r.Code, r.Body.String())
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/projects", gerenteToken, nil), http.StatusUnauthorized)

	// Reativa e troca papel -> token anterior continua inválido; novo login funciona até exclusão
	reactivateBody := []byte(`{"name":"Gerente Revog","email":"revog@test.local","role":"gerente","status":"active"}`)
	if r := doJSONReq(mux, http.MethodPut, "/api/v1/users/"+created.ID, adminToken, reactivateBody); r.Code != http.StatusOK {
		t.Fatalf("reativar usuário: esperado 200, obtido %d", r.Code)
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/projects", gerenteToken, nil), http.StatusUnauthorized)

	newToken := loginForToken(t, mux, "revog@test.local", "password123")
	if r := doJSONReq(mux, http.MethodDelete, "/api/v1/users/"+created.ID, adminToken, nil); r.Code != http.StatusNoContent {
		t.Fatalf("excluir usuário: esperado 204, obtido %d", r.Code)
	}
	assertJSONError(t, doJSONReq(mux, http.MethodGet, "/api/v1/projects", newToken, nil), http.StatusUnauthorized)
}

func TestFieldReportValidationConflictAndLocking(t *testing.T) {
	mux, adminToken := setupContractRouter(t)

	t.Run("projeto inexistente retorna 400", func(t *testing.T) {
		body := []byte(`{"id":"rdo-fk","project_id":"proj-nao-existe","report_number":"RDO-900","report_date":"2026-11-27","payload":"{}"}`)
		assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, body), http.StatusBadRequest)
	})

	t.Run("data ou status invalido retorna 400", func(t *testing.T) {
		badDate := []byte(`{"id":"rdo-dt","project_id":"proj-001","report_number":"RDO-901","report_date":"27/11/2026","payload":"{}"}`)
		assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, badDate), http.StatusBadRequest)

		badStatus := []byte(`{"id":"rdo-st","project_id":"proj-001","report_number":"RDO-902","report_date":"2026-11-27","status":"invalido","payload":"{}"}`)
		assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, badStatus), http.StatusBadRequest)
	})

	t.Run("numero duplicado no mesmo projeto retorna 409", func(t *testing.T) {
		first := []byte(`{"id":"rdo-dup-1","project_id":"proj-001","report_number":"RDO-DUP","report_date":"2026-11-27","payload":"{}"}`)
		if r := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, first); r.Code != http.StatusCreated {
			t.Fatalf("esperado 201, obtido %d (%s)", r.Code, r.Body.String())
		}
		second := []byte(`{"id":"rdo-dup-2","project_id":"proj-001","report_number":"RDO-DUP","report_date":"2026-11-27","payload":"{}"}`)
		assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, second), http.StatusConflict)
	})

	t.Run("update preserva created_at e bloqueia apos aprovacao", func(t *testing.T) {
		create := []byte(`{"id":"rdo-lock-1","project_id":"proj-001","report_number":"RDO-LOCK","report_date":"2026-11-27","status":"draft","payload":"{\"n\":1}"}`)
		r1 := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, create)
		if r1.Code != http.StatusCreated {
			t.Fatalf("esperado 201, obtido %d", r1.Code)
		}
		var v1 models.FieldReport
		if err := json.Unmarshal(r1.Body.Bytes(), &v1); err != nil {
			t.Fatalf("decodificar v1: %v", err)
		}

		approve := []byte(`{"id":"rdo-lock-1","project_id":"proj-001","report_number":"RDO-LOCK","report_date":"2026-11-27","status":"approved","version":1,"payload":"{\"n\":2}"}`)
		r2 := doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, approve)
		if r2.Code != http.StatusOK {
			t.Fatalf("esperado 200 ao aprovar, obtido %d (%s)", r2.Code, r2.Body.String())
		}
		var v2 models.FieldReport
		if err := json.Unmarshal(r2.Body.Bytes(), &v2); err != nil {
			t.Fatalf("decodificar v2: %v", err)
		}
		if v2.CreatedAt.IsZero() || !v2.CreatedAt.Equal(v1.CreatedAt) {
			t.Fatalf("created_at não preservado no update: v1=%v v2=%v", v1.CreatedAt, v2.CreatedAt)
		}

		editLocked := []byte(`{"id":"rdo-lock-1","project_id":"proj-001","report_number":"RDO-LOCK","report_date":"2026-11-27","status":"draft","version":2,"payload":"{\"n\":3}"}`)
		assertJSONError(t, doJSONReq(mux, http.MethodPost, "/api/v1/field-reports", adminToken, editLocked), http.StatusConflict)
	})
}
