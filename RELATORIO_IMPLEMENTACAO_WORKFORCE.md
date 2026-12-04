# Relatório de implementação — Workforce e alocações

## Resumo

Foi implementada a base de pessoas, vínculo opcional entre trabalhador e usuário,
alocações em OS/atividades, filtros de visão, contexto operacional de autenticação
validação de escopo de RDO, gestão de organizações/equipes e indicadores do dashboard.
As validações do backend passaram. A integração de interface e a homologação em ambiente
integrado permanecem pendentes.

## O que foi implementado

| Arquivo | Implementação |
|---|---|
| [sqlite.go](backend/internal/database/sqlite.go) | Limita o pool SQLite a uma conexão para serializar operações locais e a geração de matrículas. |
| [0004_workforce_and_assignments.sql](backend/internal/database/0004_workforce_and_assignments.sql) | Adiciona `order_number` (`PES-XXXX`), `client_id`, vínculo opcional 1:1 com usuário e alocações por pessoa/equipe, papel e período. |
| [migrations.go](backend/internal/database/migrations.go) | Registra a migration v4 e valida FKs após a reconstrução das tabelas. |
| [models.go](backend/internal/models/models.go) | Acrescenta `WorkerID`, `OrderNumber` e `VisibilityScope` ao modelo `User`. |
| [workforce.go](backend/internal/models/workforce.go) e [dashboard.go](backend/internal/models/dashboard.go) | Define contratos de pessoas, organizações, equipes, membros e indicadores relativos. |
| [rdo.go](backend/internal/models/rdo.go) | Acrescenta `OrganizationID` opcional ao modelo de equipe. |
| [assignment.go](backend/internal/models/assignment.go) | Define os modelos de alocação, payloads de criação/prorrogação/encerramento e contexto operacional. |
| [assignment_scope.go](backend/internal/repositories/assignment_scope.go) | Centraliza a correspondência por worker, vínculo legado, equipe e visibilidade de atividades. |
| [assignment_repo.go](backend/internal/repositories/assignment_repo.go) | Consulta contexto operacional e lista alocações de OS/atividades. |
| [assignment_repo_write.go](backend/internal/repositories/assignment_repo_write.go) | Cria, prorroga e encerra alocações com transação e auditoria. |
| [assignment_repo_helpers.go](backend/internal/repositories/assignment_repo_helpers.go) | Valida alvos, responsáveis e alocações duplicadas. |
| [assignment_repo_audit.go](backend/internal/repositories/assignment_repo_audit.go) | Persiste auditoria e notifica gerência quando uma frente fica sem liderança vigente. |
| [assignment_report_scope.go](backend/internal/repositories/assignment_report_scope.go) | Valida escopo, existência, status e correspondência projeto–atividade do RDO. |
| [os_repo.go](backend/internal/repositories/os_repo.go) e [activity_repo.go](backend/internal/repositories/activity_repo.go) | Adicionam filtros `active`/`history`, incluindo prazos encerrados em alocações de atividades. |
| [worker_read_repo.go](backend/internal/repositories/worker_read_repo.go), [worker_write_repo.go](backend/internal/repositories/worker_write_repo.go) e [worker_repo.go](backend/internal/repositories/worker_repo.go) | Implementam CRUD de pessoas e preservam o vínculo 1:1 com usuário. |
| [organization_repo.go](backend/internal/repositories/organization_repo.go), [team_repo.go](backend/internal/repositories/team_repo.go) e [team_member_repo.go](backend/internal/repositories/team_member_repo.go) | Implementam organizações, equipes e composição histórica com auditoria. |
| [dashboard_repo.go](backend/internal/repositories/dashboard_repo.go) | Calcula percentuais agregados e resumo do escopo individual reutilizando a consulta comum de visibilidade. |
| [assignment_service.go](backend/internal/services/assignment_service.go) e [date.go](backend/internal/services/date.go) | Validam alocações e normalizam datas `DD/MM/AAAA` ou `YYYY-MM-DD` para ISO. |
| [operations_service.go](backend/internal/services/operations_service.go) e [operations.go](backend/internal/handlers/operations.go) | Validam e encaminham `?view=`; valor inválido retorna HTTP 400. |
| [field_report_service.go](backend/internal/services/field_report_service.go) | Valida o escopo operacional antes de persistir RDO. |
| [auth_service.go](backend/internal/services/auth_service.go) | Hidrata worker, matrícula e escopo operacional no login e em `/auth/me`. |
| [worker_service.go](backend/internal/services/worker_service.go), [org_team_service.go](backend/internal/services/org_team_service.go) e [dashboard_service.go](backend/internal/services/dashboard_service.go) | Validam regras de pessoas, organizações, equipes, membros e indicadores. |
| [workers.go](backend/internal/handlers/workers.go), [org_team.go](backend/internal/handlers/org_team.go), [team_members.go](backend/internal/handlers/team_members.go) e [dashboard.go](backend/internal/handlers/dashboard.go) | Expõem endpoints de workforce e dashboard com mapeamento explícito de erros. |
| [assignments.go](backend/internal/handlers/assignments.go) e [router.go](backend/internal/router/router.go) | Expõem as operações de alocação com permissões de leitura/escrita correspondentes; rotas de vínculo de `workers` foram preservadas. |

Também foram registradas rotas de CRUD de pessoas e organizações, gestão de equipes/membros
e `GET /api/v1/dashboard/health-ratios`, além das rotas de alocação:

- `GET/POST /api/v1/work-orders/{id}/assignments`
- `PATCH /api/v1/work-orders/{id}/assignments/{assignmentId}/extend`
- `PATCH /api/v1/work-orders/{id}/assignments/{assignmentId}/close`
- `GET/POST /api/v1/activities/{id}/assignments`
- `PATCH /api/v1/activities/{id}/assignments/{assignmentId}/extend`
- `PATCH /api/v1/activities/{id}/assignments/{assignmentId}/close`

## Diferenças e ajustes em relação aos trechos fornecidos

- **Migração:** o SQL foi adaptado para preservar trabalhadores e alocações legadas.
  `user_id` antigo é convertido em `worker_id` quando há vínculo; sem vínculo, a
  alocação legada permanece registrada. Papéis legados conhecidos são normalizados.
  A migração valida integridade referencial antes de confirmar.
- **Estrutura do repositório:** o repositório extenso foi separado em arquivos por
  responsabilidade; nenhum desses arquivos excede 200 linhas.
- **Escopo de atividades:** o trecho fornecido permitia que qualquer alocação na OS
  ampliasse a visibilidade de atividades. Após auditoria, o vínculo da OS foi limitado
  a `leader`/`co_leader`, conforme a regra descrita nos comentários; o teste de
  trabalhador executor foi atualizado.
- **Datas de alocação:** a normalização compartilhada aceita `DD/MM/AAAA` e
  `YYYY-MM-DD`, convertendo para ISO antes da persistência/comparação; banco e respostas
  permanecem ISO. Datas padrão usam UTC.
- **Helpers e contratos existentes:** o CRUD foi integrado aos serviços e arquivos
  `worker_*` existentes, preservando `LinkUser`; foram reutilizados `nullableStr`,
  auditoria e classificação de FKs. `WorkerUserLinkInput` não foi duplicado.
- **Concorrência local:** `SetMaxOpenConns(1)` foi aplicado após revisar os usos de
  transação do repositório e passou no teste de criação concorrente de matrículas.
- **Tamanho dos arquivos:** a implementação foi dividida por responsabilidade e os
  arquivos alterados permaneceram abaixo de 200 linhas.
- **Erros:** foi criado `ErrTeamNotFound`, ausente no código-base. Erros de consulta,
  parsing e serialização são propagados. A hidratação de contexto em autenticação
  também propaga falhas, em vez de retornar uma sessão aparentemente válida sem os
  dados operacionais.
- **Handler de alocações:** não existia `AssignmentsHandler`; foi necessário criá-lo
  para que a instanciação e as rotas solicitadas compilassem. Ele decodifica os
  payloads e traduz erros de validação, ausência, conflito e falha interna para HTTP.

## Falhas encontradas e resolução

1. **Migração e FKs:** a reconstrução de tabelas podia deixar referências inválidas.
   A migration foi executada com tratamento específico de FKs e verificação antes
   do commit; também preserva registros legados.
2. **Escopo de RDO — parâmetros SQL:** os testes encontraram `missing argument with
   index 15`. A consulta usava `?` também para as datas de vínculo à equipe, além
   das datas da janela da alocação. Foram acrescentados os parâmetros correspondentes
   em ambas as consultas.
3. **RDO sem trabalhador vinculado:** a validação passou a bloquear corretamente o
   apontamento (403). O teste de integração foi ajustado para verificar esse bloqueio
   e, para o fluxo permitido, criar o vínculo e a alocação do encarregado.
4. **Escopo de atividade:** um teste inicialmente esperava que executor da OS visse
   atividades não atribuídas diretamente. O filtro foi restringido a liderança da OS
   e a expectativa do teste foi corrigida.
5. **Registro de rotas:** a instância solicitada dependia de um handler ausente.
   O handler foi implementado antes de registrar as rotas; os testes confirmaram
   criação, prorrogação, encerramento e listagem para OS e atividades.

## Validações executadas

Após as alterações, passaram:

- `gofmt` nos arquivos Go alterados.
- `go test ./...`, incluindo migration, criação concorrente de matrículas, CRUD de
  organizações/pessoas/equipes, datas, indicadores, escopo RDO e histórico de atividades.
- `go vet ./...`.
- `git diff --check`.

O Git emitiu avisos de conversão LF/CRLF em arquivos do workspace; não houve erro de
formatação ou whitespace associado a esses avisos.

## Pendências para operação completa

1. **Interface frontend:** integrar os endpoints de workforce/alocações, o filtro
   `?view=`, indicadores e contexto operacional (`worker_id`, `order_number` e
   `visibility_scope`) nas telas e no fluxo offline-first.
2. **Homologação:** confirmar permissões por papel, notificações de liderança órfã,
   compatibilidade dos clientes com os formatos de data e comportamento do pool SQLite
   no ambiente integrado antes da implantação.
