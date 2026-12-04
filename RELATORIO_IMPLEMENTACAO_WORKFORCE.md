# Relatório de implementação — Workforce e alocações

## Resumo

Foi implementada a base de pessoas, vínculo opcional entre trabalhador e usuário,
alocações em OS/atividades, filtros de visão, contexto operacional de autenticação
e validação de escopo de RDO. A integração HTTP das alocações também foi registrada.
As validações finais de backend passaram; a integração de interface e alguns ajustes
de integridade/contrato ainda são necessários, listados ao final.

## O que foi implementado

| Arquivo | Implementação |
|---|---|
| [0004_workforce_and_assignments.sql](backend/internal/database/0004_workforce_and_assignments.sql) | Adiciona `order_number` (`PES-XXXX`), `client_id`, vínculo opcional 1:1 com usuário e alocações por pessoa/equipe, papel e período. |
| [migrations.go](backend/internal/database/migrations.go) | Registra a migration v4 e valida FKs após a reconstrução das tabelas. |
| [models.go](backend/internal/models/models.go) | Acrescenta `WorkerID`, `OrderNumber` e `VisibilityScope` ao modelo `User`. |
| [assignment.go](backend/internal/models/assignment.go) | Define os modelos de alocação, payloads de criação/prorrogação/encerramento e contexto operacional. |
| [assignment_scope.go](backend/internal/repositories/assignment_scope.go) | Centraliza a correspondência por worker, vínculo legado ou equipe e a janela de vigência. |
| [assignment_repo.go](backend/internal/repositories/assignment_repo.go) | Consulta contexto operacional e lista alocações de OS/atividades. |
| [assignment_repo_write.go](backend/internal/repositories/assignment_repo_write.go) | Cria, prorroga e encerra alocações com transação e auditoria. |
| [assignment_repo_helpers.go](backend/internal/repositories/assignment_repo_helpers.go) | Valida alvos, responsáveis e alocações duplicadas. |
| [assignment_repo_audit.go](backend/internal/repositories/assignment_repo_audit.go) | Persiste auditoria e notifica gerência quando uma frente fica sem liderança vigente. |
| [assignment_report_scope.go](backend/internal/repositories/assignment_report_scope.go) | Valida o escopo do trabalhador para apontamentos de RDO na data informada. |
| [os_repo.go](backend/internal/repositories/os_repo.go) e [activity_repo.go](backend/internal/repositories/activity_repo.go) | Adicionam filtros `active`/`history` para listagens globais e por usuário. |
| [assignment_service.go](backend/internal/services/assignment_service.go) | Valida os payloads e oferece operações de alocação para OS e atividades. |
| [operations_service.go](backend/internal/services/operations_service.go) e [operations.go](backend/internal/handlers/operations.go) | Validam e encaminham `?view=`; valor inválido retorna HTTP 400. |
| [field_report_service.go](backend/internal/services/field_report_service.go) | Valida o escopo operacional antes de persistir RDO. |
| [auth_service.go](backend/internal/services/auth_service.go) | Hidrata worker, matrícula e escopo operacional no login e em `/auth/me`. |
| [assignments.go](backend/internal/handlers/assignments.go) e [router.go](backend/internal/router/router.go) | Expõem as operações de alocação com permissões de leitura/escrita correspondentes; rotas de vínculo de `workers` foram preservadas. |

As rotas registradas são:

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
- **Datas de alocação:** a solicitação pediu entrada `DD/MM/AAAA`, embora o trecho
  usasse `YYYY-MM-DD`. O serviço aceita `DD/MM/AAAA` e converte para ISO
  (`YYYY-MM-DD`) antes da persistência/comparação; respostas e banco permanecem ISO.
  O payload não contém campos de hora; datas padrão usam UTC.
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
- `go test -v ./...`, incluindo testes de migration, escopo de trabalhador, ciclo de
  vida de alocações, filtros de histórico e fluxo relacional de RDO.
- `go vet ./...`.
- `git diff --check`.

O Git emitiu avisos de conversão LF/CRLF em arquivos do workspace; não houve erro de
formatação ou whitespace associado a esses avisos.

## Pendências para operação completa

1. **Interface frontend:** não foram encontrados usos dos endpoints de alocação,
   `?view=`, `worker_id`, `order_number` ou `visibility_scope` no frontend. É necessário
   integrar telas para consultar/criar/prorrogar/encerrar alocações e apresentar as
   visões e contexto recebidos pela API.
2. **Gestão de trabalhadores:** o roteador mantém o endpoint de vínculo
   `PATCH /api/v1/workers/{id}/user-link`, mas não há rotas de criação/listagem de
   workers. Sem cadastro e consulta pela API, alocações dependem de dados já existentes
   ou de seed/administrador de banco. Confirmar também o fluxo de criação/consulta de
   equipes disponível para os usuários que farão alocações.
3. **Integridade projeto–atividade no RDO:** para `activityIDs` informados, o validador
   confirma vínculo operacional, mas ainda não confirma que cada atividade pertence
   ao mesmo projeto indicado no RDO. Acrescentar essa verificação antes de considerar
   completo o isolamento entre projetos.
4. **Erro de atividade inexistente:** o validador pode retornar `ErrActivityNotFound`,
   mas o handler de RDO não o traduz atualmente para uma resposta 4xx; o caso pode
   resultar em HTTP 500. Mapear esse erro como 404 ou 400.
5. **Histórico de OS:** a consulta `history` de OS inclui alocações de OS com prazo
   encerrado, mas não inclui OS abertas apenas por prazo encerrado de uma alocação de
   atividade. Confirmar a regra e, se esperado, acrescentar essa condição.
6. **Homologação:** validar no ambiente integrado as permissões por papel, notificações
   de liderança órfã, payloads `DD/MM/AAAA` dos clientes e preservação de dados no
   banco real antes da implantação.
