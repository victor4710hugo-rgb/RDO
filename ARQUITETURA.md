# Arquitetura — RDO (Versão Alfa)

Plataforma **PWA offline-first** de gestão de obras e operações de campo. Frontend Next.js 16 (App Router + IndexedDB) e API Go com SQLite (WAL + FKs).

## Árvore

```text
RDO/
├── README.md
├── ARQUITETURA.md
├── rdo_etapa_d2_modelo_e_especificacao.md
├── Docs/                                   propostas visuais
├── backend/
│   ├── .env.example
│   ├── cmd/api/main.go                     sobe API em :8080
│   └── internal/
│       ├── database/                       sqlite, migrations (0001..0003), seed, seed_catalog
│       ├── models/                         models, operations, rdo, role, sync
│       ├── repositories/                   SQL por domínio (project, os, activity, rdo, role, user, sync, catalog)
│       ├── services/                       regras de negócio (auth, user, role, operations, field_report, sync)
│       ├── handlers/                       camada HTTP JSON (health, auth, users, roles, operations, field_reports, sync)
│       └── router/                         rotas /api/v1, RBAC dinâmico e 8 suítes de testes de integração
└── frontend/
    ├── next.config.ts                      rewrites /api/:path* -> API_INTERNAL_URL
    ├── public/                             sw.js (Service Worker), icons/icon.svg
    └── src/
        ├── app/                            layout, manifest.ts, tokens.css, ui.css, globals.css
        │   ├── page.tsx                    Dashboard cockpit executivo
        │   ├── login/                      acesso split-hero
        │   ├── projetos/                   CRUD projetos + clientes inline
        │   ├── ordens-servico/             CRUD OS + filtro por projeto e status
        │   ├── atividades/                 CRUD atividades + barra Real×Previsto
        │   ├── rdo/                        RDO Master-Detail + /rdo/[id] (detalhe/aprovação)
        │   ├── sincronizacao/              fila IndexedDB (outbox) + resolução de conflitos
        │   ├── usuarios/                   CRUD usuários (admin / users.manage)
        │   └── papeis/                     gerenciador de papéis e permissões (exclusivo admin)
        ├── components/                     auth, layout, operations, rdo, roles, sync, ui, users
        ├── lib/                            api, auth-storage, offline-db, progress, status-labels, sync-engine, theme
        ├── services/                       auth, operations, rdo, roles, sync, users
        ├── theme/                          rdo-theme.json e themes.ts (paleta Tamagui Navy & Crimson)
        └── types/                          auth, role, project, os, activity, rdo, sync
```

## Camadas e Fluxos Principais

- **Backend em 3 camadas:** `handlers` só traduz HTTP/JSON; `services` valida regras de domínio, permissões e transições; `repositories` concentra todo SQL com transações e auditoria em `audit_logs`.
- **Auth e RBAC dinâmico:** JWT HS256 (`auth_version` + `status == "active"`) com permissões carregadas do banco a cada requisição (`RequirePermission`), efeito imediato ao editar papéis em `/papeis` e proteção do papel mestre `admin`.
- **RDO relacional:** persistência transacional em `field_reports` + OS, equipes, atividades (atualizando `actual_progress`), ocorrências e checklist; trava otimista (`WHERE id = ? AND version = ?`) e ciclo `draft → submitted → approved/rejected → closed` via `rdo.write` / `rdo.approve`.
- **Offline-first e Sync:** cache de leitura e `outbox` persistente em IndexedDB (`rdo_offline_v1`), sessão local preservada offline (`rdo_auth_user`), sync via `/api/v1/sync/pull` e `/api/v1/sync/push` com detecção de conflitos em `sync_conflicts` e revisão humana explícita.

## Regras

- Nunca misturar acesso ao banco dentro das rotas HTTP.
- Arquivos com no máximo 200 linhas (dividir componentes/serviços antes de 160 linhas no frontend).
- Nunca excluir dados locais porque um envio falhou.
- Não marcar como sincronizado antes da confirmação HTTP do servidor.
- Identificadores únicos e controle de versão; sem "última gravação vence".
- Nenhum fato é confirmado por IA sem revisão humana.
- Proibido `localhost` fixo no frontend; sempre usar `/api/v1` via proxy/rewrites.
