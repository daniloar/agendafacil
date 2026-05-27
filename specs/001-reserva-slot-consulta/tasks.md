---

description: "Lista de tarefas para implementação da feature Reserva de Slot de Consulta (F01)"
---

# Tasks: Reserva de Slot de Consulta (F01)

**Input**: Design documents from `/specs/001-reserva-slot-consulta/`

**Stack**: Go 1.22+ | Echo v4 | pgx v5 | sqlc | golang-migrate | slog | Docker

**Organização**: Tarefas agrupadas por user story para implementação e teste independentes.

## Formato: `[ID] [P?] [Story] Descrição com caminho do arquivo`

- **[P]**: Pode rodar em paralelo (arquivos diferentes, sem dependências bloqueantes)
- **[Story]**: A qual user story esta tarefa pertence (US1, US2, US3)

---

## Phase 1: Setup (Infraestrutura Compartilhada)

**Objetivo**: Inicialização do projeto e estrutura básica

- [X] T001 Criar estrutura de diretórios do projeto conforme plan.md (`cmd/server/`, `internal/domain/`, `internal/usecase/`, `internal/repository/`, `internal/handler/`, `internal/infra/`, `tests/`)
- [X] T002 Inicializar módulo Go com `go mod init github.com/agendafacil/agendafacil` e adicionar dependências (echo/v4, pgx/v5, golang-migrate, google/uuid, stretchr/testify) em `go.mod`
- [X] T003 [P] Criar `docker-compose.yml` na raiz com serviços postgres e redis (portas 5432 e 6379)
- [X] T004 [P] Criar `sqlc.yaml` na raiz com configuração de geração de código para `internal/infra/db/sqlc/`

**Checkpoint**: Estrutura pronta — pode iniciar Phase 2

---

## Phase 2: Foundational (Pré-requisitos Bloqueantes)

**Objetivo**: Infraestrutura central que DEVE estar completa antes de qualquer user story

**⚠️ CRÍTICO**: Nenhuma user story pode começar até esta fase estar completa

- [X] T005 Criar entidades de domínio em `internal/domain/slot.go` — struct `Slot`, tipo `SlotStatus`, constantes `StatusAvailable/Reserved/Confirmed`, método `IsLockValid(now time.Time) bool`
- [X] T006 [P] Criar erros de domínio em `internal/domain/errors.go` — `ErrSlotUnavailable`, `ErrReservationExpired`, `ErrSlotNotFound`
- [X] T007 [P] Criar entidade `Reservation` em `internal/domain/reservation.go` — campos: ID, SlotID, PatientID, ReservedUntil, Status
- [X] T008 [P] Criar entidade `WaitlistEntry` em `internal/domain/waitlist.go` — campos: ID, SlotID, PatientID, CreatedAt, NotifiedAt
- [X] T009 Criar migration inicial `internal/infra/db/migrations/000001_create_slots.up.sql` — tabela `slots` com TIMESTAMPTZ, CHECK constraint de status, CONSTRAINT slots_no_overlap (EXCLUDE USING gist), índices `idx_slots_doctor_date` e `idx_slots_expired_reserved`
- [X] T010 [P] Criar migration reversa `internal/infra/db/migrations/000001_create_slots.down.sql`
- [X] T011 Criar migration `internal/infra/db/migrations/000002_create_appointments.up.sql` — tabela `appointments` com FK para slots, UNIQUE em slot_id, índices por patient_id e doctor_id
- [X] T012 [P] Criar migration reversa `internal/infra/db/migrations/000002_create_appointments.down.sql`
- [X] T013 Criar migration `internal/infra/db/migrations/000003_create_waitlist.up.sql` — tabela `waitlist_entries` com FK para slots ON DELETE CASCADE, UNIQUE (slot_id, patient_id), índice parcial `idx_waitlist_slot_created`
- [X] T014 [P] Criar migration reversa `internal/infra/db/migrations/000003_create_waitlist.down.sql`
- [X] T015 Criar queries sqlc em `internal/infra/db/sqlc/queries.sql` — `TryReserveSlot :one`, `GetSlot :one`, `ExpireReservations :many`, `ListAvailableSlots :many`, `CreateAppointment :one`, `AddWaitlistEntry :one`, `GetNextWaitlistEntry :one`, `MarkWaitlistNotified :exec`
- [X] T016 Executar `sqlc generate` para gerar código tipado em `internal/infra/db/sqlc/`
- [X] T017 Criar interface `SlotRepository` em `internal/repository/slot_repository.go` — métodos: `TryReserveSlot`, `GetSlot`, `ExpireReservations`, `ListAvailableSlots`
- [X] T018 [P] Criar interface `ReservationRepository` em `internal/repository/reservation_repository.go` — métodos: `GetByID`, `Create`
- [X] T019 [P] Criar interface `WaitlistRepository` em `internal/repository/waitlist_repository.go` — métodos: `Add`, `GetNext`, `MarkNotified`
- [X] T020 Criar cliente PostgreSQL em `internal/infra/db/client.go` — função `NewPool(databaseURL string) (*pgxpool.Pool, error)` com validação de conexão
- [X] T021 [P] Criar cliente Redis em `internal/infra/redis/client.go` — função `NewClient(redisURL string) (*redis.Client, error)`
- [X] T022 Implementar middleware de request_id em `internal/handler/middleware.go` — gera UUID por request, injeta em context, adiciona header `X-Request-ID` na response
- [X] T023 [P] Implementar middleware de log estruturado em `internal/handler/middleware.go` — slog JSON com campos: `request_id`, `method`, `path`, `status`, `latency`
- [X] T024 [P] Implementar middleware de error handling centralizado em `internal/handler/middleware.go` — mapeia erros de domínio para HTTP status + JSON envelope de erro com `error` key e `message`
- [X] T025 Criar configuração de ambiente em `internal/infra/config.go` — lê `DATABASE_URL`, `REDIS_URL`, `SERVER_PORT`, `EXPIRATION_INTERVAL`, `LOG_LEVEL`; falha no startup se algum estiver ausente
- [X] T026 Criar bootstrap do servidor em `cmd/server/main.go` — instancia Echo, DB pool, Redis client, repositories, usecases, handlers, e inicia servidor; configura slog JSON handler global

**Checkpoint**: Fundação pronta — implementação das user stories pode começar em paralelo

---

## Phase 3: User Story 1 — Reserva bem-sucedida de slot (Priority: P1) 🎯 MVP

**Objetivo**: Paciente escolhe slot disponível, sistema aplica soft lock de 15 minutos e permite confirmação dentro do prazo

**Independent Test**: Criar slot disponível → POST /api/v1/reservations → verificar status 201 com `reserved_until` = agora + 15min → POST /api/v1/reservations/:id/confirm → verificar status 200 com `status: "confirmed"` → verificar slot indisponível para segunda reserva

### Implementação — User Story 1

- [X] T027 [P] [US1] Implementar `SlotRepository` PostgreSQL em `internal/repository/postgres/slot_repository.go` — método `TryReserveSlot` usando query sqlc gerada; mapear `pgx.ErrNoRows` para `ErrSlotUnavailable`; retornar `Slot` com campos preenchidos
- [X] T028 [P] [US1] Implementar `SlotRepository` PostgreSQL — método `GetSlot` em `internal/repository/postgres/slot_repository.go` — busca por ID, mapeia not found para `ErrSlotNotFound`
- [X] T029 [P] [US1] Implementar `SlotRepository` PostgreSQL — método `ListAvailableSlots` em `internal/repository/postgres/slot_repository.go` — filtra por doctor_id e date (UTC range)
- [X] T030 [P] [US1] Implementar `ReservationRepository` PostgreSQL em `internal/repository/postgres/reservation_repository.go` — método `GetByID` e `Create`; `Create` insere na tabela `appointments`
- [X] T031 [US1] Implementar usecase `ReserveSlot` em `internal/usecase/reserve_slot.go` — struct com `SlotRepository`; método `Execute(ctx, patientID, slotID)` chama `repo.TryReserveSlot`; log estruturado slog DEBUG com campos `slot_id`, `patient_id`, `result`; retorna `Slot` ou erro de domínio
- [X] T032 [US1] Implementar usecase `ConfirmReservation` em `internal/usecase/confirm_reservation.go` — método `Execute(ctx, slotID)` verifica `reserved_until >= now`, atualiza status para `confirmed`, cria registro em `appointments`; retorna erro `ErrReservationExpired` se prazo vencido
- [X] T033 [US1] Implementar handler `POST /api/v1/reservations` em `internal/handler/reserve_handler.go` — valida payload (slot_id, patient_id UUIDs obrigatórios), chama usecase, retorna 201 com envelope JSON conforme contrato; mapeia `ErrSlotUnavailable` → 409, `ErrSlotNotFound` → 404, validação → 422
- [X] T034 [US1] Implementar handler `POST /api/v1/reservations/:id/confirm` em `internal/handler/confirm_handler.go` — extrai slot_id do path, chama usecase ConfirmReservation, retorna 200 com appointment JSON; mapeia `ErrReservationExpired` → 410, not found → 404
- [X] T035 [US1] Implementar handler `GET /api/v1/slots` em `internal/handler/slots_handler.go` — valida query params `doctor_id` (UUID) e `date` (YYYY-MM-DD), converte date para UTC range, chama `SlotRepository.ListAvailableSlots`, retorna 200 com array de slots
- [X] T036 [US1] Registrar rotas no Echo em `cmd/server/main.go` — `POST /api/v1/reservations`, `POST /api/v1/reservations/:id/confirm`, `GET /api/v1/slots`; aplicar middlewares request_id, log e error handler
- [X] T037 [US1] Escrever testes de integração happy path em `tests/integration/slot_reserve_test.go` — cenários: reserva bem-sucedida, confirmação dentro do prazo, slot indisponível após reserva

**Checkpoint**: US1 completa — reserva e confirmação funcionais e testáveis de forma independente

---

## Phase 4: User Story 2 — Conflito de reserva simultânea (Priority: P1)

**Objetivo**: Garantir que apenas um paciente consiga reservar um slot em condição de corrida — o segundo recebe 409

**Independent Test**: Disparar N goroutines simultâneas para o mesmo slot → verificar exatamente 1 sucesso + N-1 retornos com `{"error": "slot_unavailable"}` → verificar 0 agendamentos duplicados no banco

### Implementação — User Story 2

- [X] T038 [US2] Escrever testes de concorrência em `tests/integration/slot_concurrency_test.go` — executar com `-race`; N goroutines (default 10) para o mesmo slot; assert: exatamente 1 reserva criada, N-1 erros 409; assert: 0 registros duplicados em `slots` para o mesmo slot_id
- [X] T039 [US2] Validar UPDATE atômico em `internal/repository/postgres/slot_repository.go` — verificar que `TryReserveSlot` usa apenas o UPDATE com `WHERE status = 'available'` sem SELECT FOR UPDATE; adicionar comentário explicando a garantia de atomicidade do PostgreSQL
- [X] T040 [US2] Verificar mapeamento de erro no handler `internal/handler/reserve_handler.go` — `ErrSlotUnavailable` retorna 409 com body `{"error": "slot_unavailable", "message": "O slot selecionado não está disponível."}` e header `X-Request-ID`

**Checkpoint**: US2 completa — concorrência garantida por UPDATE atômico; testes com `-race` passando

---

## Phase 5: User Story 3 — Retry automático em reserva expirada (Priority: P2)

**Objetivo**: Se `reserved_until < now`, sistema executa segunda tentativa automaticamente; se lock ainda válido (`>= now`), retorna `ErrSlotUnavailable` imediatamente sem retry

**Independent Test**: Criar slot com `reserved_until` no passado (expired) → POST /api/v1/reservations → verificar 201 (retry automático executado); criar slot com `reserved_until` futuro (lock válido) → POST → verificar 409 sem segunda tentativa nos logs

### Implementação — User Story 3

- [X] T041 [US3] Implementar lógica de retry em `internal/usecase/reserve_slot.go` — loop máximo 2 tentativas; após primeiro `ErrSlotUnavailable`: chamar `repo.GetSlot` para ler `reserved_until`; se `reserved_until >= now.UTC()` retornar `ErrSlotUnavailable` imediatamente; se `< now.UTC()` executar segunda tentativa; segunda falha retorna `ErrSlotUnavailable`
- [X] T042 [US3] Adicionar log estruturado slog DEBUG/INFO a cada tentativa em `internal/usecase/reserve_slot.go` — campos obrigatórios: `attempt` (int), `slot_id` (uuid), `reserved_until` (time), `result` (error string)
- [X] T043 [US3] Escrever testes unitários do retry em `tests/unit/reserve_slot_test.go` — com mock de `SlotRepository`; cenário 1: primeira tentativa falha com lock expirado → segunda tem sucesso; cenário 2: lock ainda válido → retorna erro imediatamente sem segunda tentativa; cenário 3: ambas tentativas falham (race condition) → retorna `ErrSlotUnavailable`

**Checkpoint**: US3 completa — retry automático funcional; log de tentativas visível em modo DEBUG

---

## Phase 6: Job de Expiração + Fila de Espera (Priority: P2)

**Objetivo**: Liberar slots expirados automaticamente (ticker 30s) e notificar próximo na fila de espera

**Independent Test**: Criar slot reservado com `reserved_until` expirado → aguardar até 60s → verificar slot retorna para `status = 'available'` sem intervenção manual; adicionar entrada na fila de espera → expirar reserva → verificar `notified_at` preenchido na fila

### Implementação — Job de Expiração

- [X] T044 Implementar `SlotRepository` — método `ExpireReservations` em `internal/repository/postgres/slot_repository.go` — UPDATE com `WHERE status = 'reserved' AND reserved_until < $1 RETURNING id`; retorna lista de IDs liberados
- [X] T045 Implementar `WaitlistRepository` PostgreSQL em `internal/repository/postgres/waitlist_repository.go` — métodos `Add(ctx, slotID, patientID)`, `GetNext(ctx, slotID)` (FIFO por created_at WHERE notified_at IS NULL), `MarkNotified(ctx, entryID)`
- [X] T046 Implementar job de expiração em `internal/usecase/expiration_job.go` — função `StartJob(ctx context.Context, slotRepo SlotRepository, waitlistRepo WaitlistRepository, interval time.Duration)`; goroutine com `time.NewTicker(interval)`; ao liberar slots: para cada ID liberado, chamar `waitlistRepo.GetNext` e se existir `MarkNotified`; cancelar graciosamente via `ctx.Done()`
- [X] T047 Integrar job de expiração no `cmd/server/main.go` — `go expiration.StartJob(ctx, slotRepo, waitlistRepo, 30*time.Second)` após inicialização dos repositórios
- [X] T048 [P] Escrever testes de integração do job de expiração em `tests/integration/slot_reserve_test.go` — criar reserva expirada, chamar `ExpireReservations` diretamente, verificar status volta para `available`
- [X] T049 [P] Escrever testes unitários do expiration job em `tests/unit/expiration_job_test.go` — mock de SlotRepository e WaitlistRepository; verificar que `ExpireReservations` é chamado a cada tick; verificar que `GetNext` e `MarkNotified` são chamados para cada slot liberado
- [X] T050 [P] Escrever testes de integração da fila de espera em `tests/integration/waitlist_test.go` — adicionar N entradas para mesmo slot, expirar reserva, verificar que primeira entrada (FIFO) recebe `notified_at`

**Checkpoint**: Job de expiração funcionando; slots liberados em até 60s; fila de espera notificada

---

## Phase 7: Polish & Cross-Cutting Concerns

**Objetivo**: Estabilidade, observabilidade e validação de integração completa

- [X] T051 [P] Executar quickstart.md completo: `docker compose up -d postgres redis`, rodar migrations, `sqlc generate`, `go run cmd/server/main.go`; verificar todos os endpoints respondem conforme contratos em `contracts/http-api.md`
- [X] T052 [P] Executar suite de testes com race detector: `go test -race ./...`; todos os testes DEVEM passar; zero race conditions reportadas
- [X] T053 [P] Verificar que todos os campos de timestamp no banco são `TIMESTAMPTZ` e que Go usa `.UTC()` em todas as comparações — revisar `reserve_slot.go`, `confirm_reservation.go`, `expiration_job.go`
- [X] T054 [P] Validar variáveis de ambiente obrigatórias no startup em `internal/infra/config.go` — servidor DEVE falhar com mensagem clara se `DATABASE_URL`, `REDIS_URL`, `SERVER_PORT`, `EXPIRATION_INTERVAL` ausentes
- [X] T055 Verificar cobertura de testes mínima: `go test -cover ./...` — meta 80%; focar em `internal/usecase/` e `internal/repository/postgres/`
- [X] T056 [P] Criar `.env.example` na raiz com todas as variáveis de ambiente documentadas

---

## Dependências e Ordem de Execução

### Dependências entre Phases

- **Phase 1 (Setup)**: Nenhuma — iniciar imediatamente
- **Phase 2 (Foundational)**: Depende de Phase 1 — BLOQUEIA todas as user stories
- **Phase 3 (US1)**: Depende de Phase 2 — pode iniciar após Foundational
- **Phase 4 (US2)**: Depende de Phase 2 + T027 (TryReserveSlot implementado) — pode rodar em paralelo com US1 após T027
- **Phase 5 (US3)**: Depende de T031 (usecase ReserveSlot base) — adiciona retry logic sobre a base da US1
- **Phase 6 (Expiração)**: Depende de T044 (ExpireReservations repo) — pode rodar em paralelo com US3
- **Phase 7 (Polish)**: Depende de todas as phases anteriores

### Dependências Dentro de Cada User Story

- T005-T008 (entidades) → T009-T015 (migrations + queries) → T016 (sqlc generate) → T017-T019 (interfaces) → T020-T026 (infra + bootstrap)
- US1: T027-T030 (repositórios) → T031-T032 (usecases) → T033-T035 (handlers) → T036 (rotas)
- US3: T031 (usecase base) → T041 (retry logic) → T042 (logs)
- Expiração: T044 (repo) + T045 (waitlist repo) → T046 (job) → T047 (integração main)

### Oportunidades de Paralelização

- T003, T004 podem rodar em paralelo com T002
- T006, T007, T008 podem rodar em paralelo com T005
- T010, T012, T014 (migrations down) podem rodar em paralelo com respectivas up
- T027, T028, T029, T030 podem rodar em paralelo entre si
- T048, T049, T050 podem rodar em paralelo entre si
- T051–T056 podem rodar em paralelo entre si

---

## Paralelo por User Story

```bash
# Phase 2 — tarefas paralelas:
Task T006: "Criar errors.go"
Task T007: "Criar reservation.go"
Task T008: "Criar waitlist.go"

# Phase 3 — repos em paralelo após T016:
Task T027: "Implementar SlotRepository.TryReserveSlot"
Task T028: "Implementar SlotRepository.GetSlot"
Task T029: "Implementar SlotRepository.ListAvailableSlots"
Task T030: "Implementar ReservationRepository"

# Phase 6 — testes em paralelo:
Task T048: "Testes integração expiração"
Task T049: "Testes unitários expiration_job"
Task T050: "Testes integração waitlist"
```

---

## Estratégia de Implementação

### MVP Mínimo (User Story 1 apenas)

1. Completar Phase 1: Setup
2. Completar Phase 2: Foundational (CRÍTICO — bloqueia tudo)
3. Completar Phase 3: User Story 1
4. **PARAR E VALIDAR**: `curl` contra os endpoints conforme quickstart.md
5. Deploy/demo se aprovado

### Entrega Incremental

1. Setup + Foundational → fundação pronta
2. US1 → reserva e confirmação funcionais → Demo MVP
3. US2 → concorrência garantida → `go test -race` passando
4. US3 → retry automático → experiência melhorada
5. Phase 6 → expiração automática + fila de espera
6. Polish → validação final e cobertura

---

## Notas

- `[P]` = arquivos diferentes, sem dependências bloqueantes entre si
- `[US*]` = rastreabilidade para user story específica
- Todos os timestamps DEVEM ser UTC — `TIMESTAMPTZ` no banco, `.UTC()` em Go
- `go test -race ./...` é PR blocker — não merge sem passar
- UPDATE atômico (`WHERE status = 'available'`) é a garantia central de concorrência — não usar SELECT FOR UPDATE
- slog JSON é o único logger; não usar `fmt.Println` ou `log.Printf` no código de produção
