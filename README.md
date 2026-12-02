# RDO — Gestão de Obras e Operações de Campo (Versão Alfa)

Plataforma **PWA offline-first** para gestão de obras, clientes, projetos, ordens de serviço (OS), atividades e Relatórios Diários de Obra (RDO), com API Go + SQLite e frontend Next.js 16 (App Router).

## Funcionalidades implementadas

- **Autenticação, RBAC Dinâmico e Gerenciador de Papéis (`/papeis`):**
  - Login via JWT HS256 (`POST /api/v1/auth/login`) com validação de `status == "active"`, revogação imediata via `auth_version` e carregamento vivo de permissões por requisição.
  - Gerenciador exclusivo de `admin` para criar, editar, excluir e atribuir 13 permissões granulares por módulo (`projects.*`, `work_orders.*`, `activities.*`, `rdo.read`, `rdo.write`, `rdo.approve`, `sync.*`, `users.manage`, `roles.manage`), protegendo o papel mestre `admin`.
- **Gestão de Usuários (`/usuarios`):** CRUD completo com soft delete e proteção contra autoexclusão/autorebaixamento.
- **CRUD Operacional (`/projetos`, `/ordens-servico`, `/atividades`):** cadastro inline de clientes, projetos, OS e atividades com soft delete, auditoria em `audit_logs`, KPIs, chips de filtro e barras de progresso **Real × Previsto**.
- **RDO Relacional + Aprovação Gerencial (`/rdo` e `/rdo/[id]`):**
  - Persistência transacional em `field_reports`, `field_report_work_orders`, `field_report_teams`, `field_report_activities`, `occurrences` e checklists versionados.
  - Fluxo `draft → submitted → approved/rejected → closed` controlado por `rdo.write` e `rdo.approve` (habilitado por padrão para `gerente`), com atualização automática de `activities.actual_progress`, trava otimista de versão e bloqueio de edição após aprovação/fechamento.
- **PWA, Offline-first e Sincronização Real (`/sincronizacao`):**
  - Manifesto PWA (`manifest.ts`) + Service Worker (`public/sw.js`) + banco local IndexedDB (`cache` + `outbox`) + sessão local persistida offline (`rdo_auth_user`, limpa apenas em `401`/`403` reais).
  - Em falha de rede, RDOs são gravados localmente sem descarte de dados, exibidos com selo `Offline` em `/rdo` (editáveis localmente) e sincronizados via `POST /api/v1/sync/push` e `GET /api/v1/sync/pull` assim que a conexão retorna.
  - Detecção de conflitos em `sync_conflicts` (sem *last-write-wins*) com revisão humana (`keep_server` ou `apply_client`).
- **Identidade Visual Alfa:** escala Tamagui (`Industrial Navy & Crimson`) em CSS Variables puras (claro e escuro) com contraste WCAG 2.1 AA/AAA verificado.

## Tecnologias

- **Frontend:** Next.js 16 (App Router + Turbopack), React 19, TypeScript 5, ESLint 9, IndexedDB nativo, PWA.
- **Backend:** Go 1.27 (`net/http`), SQLite (`modernc.org/sqlite`, WAL + `PRAGMA foreign_keys=ON`), `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `google/uuid`.

## Configuração e execução

### 1. Backend (Go)

Copie [backend/.env.example](backend/.env.example) para `backend/.env` e defina `JWT_SECRET`, `ADMIN_EMAIL` e `ADMIN_PASSWORD`.

```sh
cd backend
go mod download
go run ./cmd/api
```

A API sobe em `http://localhost:8080` e inicializa `backend/data/rdo.db` (migrations versionadas com checksum SHA-256 + seed idempotente).

### 2. Frontend (Next.js PWA)

```sh
cd frontend
npm ci
npm run dev
```

Acesse `http://localhost:3000`. Todas as requisições usam caminhos relativos `/api/v1` via proxy em `frontend/next.config.ts` (`API_INTERNAL_URL`, padrão `http://127.0.0.1:8080`), funcionando normalmente em rede local e Android.

## Testes e verificações

```sh
# Backend
cd backend
go test -v ./...
go build ./cmd/api

# Frontend
cd frontend
npx tsc --noEmit
npm run lint
npm run build
```

## Principais rotas da API (`/api/v1`)

| Método | Rota | Permissão | Descrição |
|---|---|---|---|
| `GET` / `POST` | `/health`, `/auth/login` | Público | Saúde da API e login JWT |
| `GET` | `/auth/me` | Autenticado | Usuário e permissões vivas |
| `GET/POST/PUT/DELETE` | `/permissions`, `/roles` | `admin` | Gerenciador de papéis e permissões |
| `GET/POST/PUT/DELETE` | `/users` | `users.manage` | Gestão de usuários |
| `GET/POST/PUT/DELETE` | `/clients`, `/projects`, `/work-orders`, `/activities` | `*.read` / `*.write` | CRUD operacional |
| `GET/POST` | `/teams`, `/checklist-templates`, `/field-reports`, `/field-reports/{id}` | `rdo.read` / `rdo.write` | Catálogos e RDO relacional |
| `POST` | `/field-reports/{id}/status` | `rdo.write` / `rdo.approve` | Envio, aprovação, rejeição e fechamento |
| `GET/POST` | `/sync/pull`, `/sync/push`, `/sync/conflicts`, `/sync/conflicts/{id}/resolve` | `sync.*` / `rdo.*` | Sincronização offline e conflitos |
