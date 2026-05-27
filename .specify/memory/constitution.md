<!--
SYNC IMPACT REPORT
==================
Version change: [unversioned template] → 1.0.0
Version bump rationale: MAJOR — first concrete constitution replacing blank template.

Modified principles:
  - [PRINCIPLE_1_NAME] → I. Concorrência Sem Lock Pessimista
  - [PRINCIPLE_2_NAME] → II. UTC Interno Obrigatório
  - [PRINCIPLE_3_NAME] → III. Testes de Concorrência Obrigatórios
  - [PRINCIPLE_4_NAME] → IV. Stack Canônica
  - [PRINCIPLE_5_NAME] → V. Escopo Delimitado

Added sections:
  - Restrições de Escopo (replaces [SECTION_2_NAME])
  - Padrões de Qualidade (replaces [SECTION_3_NAME])

Removed sections: none

Templates requiring updates:
  ✅ .specify/templates/plan-template.md — Constitution Check section aligned;
     references concurrency tests and UTC constraint (no structural edits needed;
     gates content is filled at plan time).
  ✅ .specify/templates/spec-template.md — no structural changes required;
     edge cases and requirements sections already support concurrency scenarios.
  ✅ .specify/templates/tasks-template.md — no structural changes required;
     test tasks and foundational phase accommodate concurrency test requirements.

Deferred items: none
Follow-up TODOs: none
-->

# AgendaFácil Constitution

## Core Principles

### I. Concorrência Sem Lock Pessimista

Reservas DEVEM ser realizadas via `UPDATE ... WHERE status = 'available' RETURNING id`
(atualização atômica). Locks pessimistas de banco (`SELECT FOR UPDATE`, `LOCK TABLE`)
são PROIBIDOS. Transações longas que bloqueiam linhas são PROIBIDAS.

Redis PODE ser usado para coordenação de estado efêmero (ex: TTL de reserva tentativa),
mas nunca como substituto ao commit atômico no PostgreSQL.

Justificativa: locks pessimistas criam gargalos severos em alta concorrência e aumentam
latência de fila. A abordagem atômica via `UPDATE WHERE` garante correção sem serializar
requisições desnecessariamente.

### II. UTC Interno Obrigatório

Todos os timestamps armazenados e processados internamente DEVEM estar em UTC.
Conversão de fuso horário DEVE ocorrer exclusivamente na camada de apresentação
(response serialization / frontend).

Campos de banco DEVEM usar `TIMESTAMPTZ`. Nenhum serviço Go DEVE gravar ou comparar
timestamps com timezone local. `time.Now()` só é aceitável seguido de `.UTC()`.

Justificativa: dados médicos com horários inconsistentes causam erros críticos de
agendamento. UTC como fonte única elimina bugs de DST e ambiguidade de fuso.

### III. Testes de Concorrência Obrigatórios

O fluxo de reserva de agendamento DEVE ter testes de concorrência que:

- Disparam N requisições simultâneas para o mesmo slot.
- Verificam que exatamente 1 reserva é confirmada e N-1 recebem conflito.
- Rodam em CI com `go test -race`.

Testes de concorrência são BLOQUEADORES de merge — PRs que alteram o fluxo de reserva
sem esses testes DEVEM ser rejeitados.

Justificativa: o invariante de "um slot = uma reserva" é a propriedade mais crítica do
sistema. Sem testes de concorrência, regressões são silenciosas e potencialmente
catastróficas para pacientes.

### IV. Stack Canônica

A stack aprovada é: **Go + Echo** (HTTP), **PostgreSQL** (persistência),
**Redis** (cache / coordenação efêmera), **Docker** (containerização).

Introdução de novos componentes de infraestrutura (outro banco, broker, etc.) requer
justificativa explícita e aprovação antes de qualquer implementação.

Justificativa: desvios de stack não aprovados aumentam carga operacional e fragmentam
conhecimento da equipe.

### V. Escopo Delimitado

Os seguintes itens estão FORA DO ESCOPO e NUNCA devem ser implementados neste projeto:

- Processamento de pagamento real (cobrança, gateways, transações financeiras).
- Autenticação e gerenciamento de usuários (login, OAuth, sessões, senhas).

Stubs ou mocks para integração com esses sistemas são permitidos apenas para testes.

Justificativa: manter escopo restrito garante foco, reduz superfície de ataque e
evita responsabilidades regulatórias (PCI-DSS, dados financeiros) fora do objetivo
do projeto.

## Restrições de Escopo

- **Fora do escopo**: processamento de pagamento real; autenticação de usuários.
- **Dentro do escopo**: listagem de slots disponíveis, criação de reservas, cancelamento,
  consulta de agendamentos.
- Qualquer expansão de escopo requer atualização desta constituição antes da implementação.

## Padrões de Qualidade

- Todo endpoint DEVE ter tratamento explícito de erro com códigos HTTP semânticos.
- Logs DEVEM ser estruturados (JSON) e incluir `request_id` rastreável.
- Migrations de banco DEVEM ser versionadas e reversíveis.
- Variáveis de ambiente DEVEM ser validadas no startup; falha de validação DEVE
  impedir inicialização do serviço.
- Cobertura de testes de integração DEVE incluir caminhos de erro (slot indisponível,
  recurso não encontrado, payload inválido).

## Governance

Esta constituição tem precedência sobre quaisquer outras convenções ou práticas
documentadas no projeto.

**Procedimento de emenda**:

1. Propor alteração com justificativa em PR dedicado.
2. Incrementar `CONSTITUTION_VERSION` conforme regra semântica:
   MAJOR = remoção/redefinição de princípio; MINOR = adição de princípio ou seção;
   PATCH = clarificação ou correção de texto.
3. Atualizar `LAST_AMENDED_DATE` para a data do merge.
4. Verificar consistência com templates em `.specify/templates/`.

**Revisão de conformidade**: todo PR DEVE verificar conformidade com os princípios
de concorrência (P.I), UTC (P.II) e cobertura de testes (P.III) antes do merge.

**Version**: 1.0.0 | **Ratified**: 2026-05-26 | **Last Amended**: 2026-05-26
