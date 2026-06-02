# Plano de Implementação: Reserva de Slot de Consulta (F01)

**Branch**: `001-reserva-slot-consulta` | **Data**: 2026-05-27 | **Spec**: [spec.md](./spec.md)

**Entrada**: Especificação de feature em `/specs/001-reserva-slot-consulta/spec.md`

## Resumo

Implementar reserva de slot de consulta com soft lock de 10 minutos via UPDATE atômico no PostgreSQL. Inclui job de expiração automática (goroutine + ticker 30s), retry inteligente com checagem de `reserved_until`, fila de espera persistida em PostgreSQL, e Clean Architecture com camadas handler → usecase → repository.

## Contexto Técnico

**Linguagem/Versão**: Go 1.22+

**Dependências Principais**:
- Echo v4 (HTTP)
- pgx v5 (driver PostgreSQL)
- sqlc (geração de queries tipadas)
- golang-migrate (migrações de banco)
- testify (testes)
- slog (log estruturado JSON)

**Storage**: PostgreSQL (reservas, slots, fila de espera) + Redis (cache efêmero — TTL de reserva tentativa, futuro)

**Testes**: `go test ./...` com `-race`; testes de concorrência obrigatórios (PR blocker)

**Plataforma Alvo**: Linux server (Docker)

**Tipo de Projeto**: Web service (REST API)

**Metas de Performance**: Reserva de slot < 2s (SC-002); liberação de slots expirados < 60s após vencimento (SC-003)

**Restrições**: UPDATE atômico sem SELECT FOR UPDATE; timestamps obrigatoriamente UTC; sem lock pessimista

**Escala/Escopo**: Concorrência em slots (N req simultâneas → 1 sucesso + N-1 conflito)

## Constitution Check

*GATE: deve passar antes da Fase 0. Re-verificar após Fase 1.*

| # | Princípio | Status | Evidência no Design |
|---|-----------|--------|---------------------|
| I | Concorrência sem lock pessimista | ✅ PASS | TryReserve usa `UPDATE ... WHERE status = 'available' RETURNING id`; `SELECT FOR UPDATE` proibido; transações longas proibidas |
| II | UTC interno obrigatório | ✅ PASS | `reserved_until`, `created_at`, todos os campos usam `TIMESTAMPTZ`; Go usa `time.Now().UTC()` |
| III | Testes de concorrência obrigatórios | ✅ PASS | Testes concorrentes planejados em `tests/integration/slot_concurrency_test.go`; CI com `-race` |
| IV | Stack canônica | ✅ PASS | Go + Echo + PostgreSQL + Redis + Docker — nenhum componente novo |
| V | Escopo delimitado | ✅ PASS | Sem pagamento real; sem autenticação própria (paciente assume autenticado); fila de espera em PostgreSQL (não novo broker) |

**Resultado**: TODOS OS GATES PASSAM — prosseguir para Fase 0.

## Estrutura do Projeto

### Documentação (esta feature)

```text
specs/001-reserva-slot-consulta/
├── plan.md              # Este arquivo
├── research.md          # Saída Fase 0
├── data-model.md        # Saída Fase 1
├── quickstart.md        # Saída Fase 1
├── contracts/           # Saída Fase 1
│   └── http-api.md
└── tasks.md             # Saída /speckit-tasks (não criado aqui)
```

### Código-Fonte (raiz do repositório)

```text
cmd/
└── server/
    └── main.go                 # Bootstrap: Echo, DB, Redis, jobs

internal/
├── domain/
│   ├── slot.go                 # Entidade Slot (status, campos)
│   ├── reservation.go          # Entidade Reserva
│   ├── errors.go               # ErrSlotUnavailable, ErrReservationExpired, etc.
│   └── waitlist.go             # Entidade FilaDeEspera
├── usecase/
│   ├── reserve_slot.go         # TryReserve + retry logic + log estruturado
│   ├── confirm_reservation.go  # Confirmar reserva dentro do prazo
│   └── expiration_job.go       # Goroutine ticker 30s + libera slots expirados
├── repository/
│   ├── slot_repository.go      # Interface
│   ├── reservation_repository.go
│   ├── waitlist_repository.go
│   └── postgres/
│       ├── slot_repository.go      # Implementação pgx + sqlc
│       ├── reservation_repository.go
│       └── waitlist_repository.go
├── handler/
│   ├── reserve_handler.go      # POST /reservations
│   ├── confirm_handler.go      # POST /reservations/:id/confirm
│   └── middleware.go           # request_id, log, error handling
└── infra/
    ├── db/
    │   ├── migrations/         # golang-migrate, TIMESTAMPTZ, reversíveis
    │   └── sqlc/               # queries geradas
    └── redis/
        └── client.go

tests/
├── integration/
│   ├── slot_reserve_test.go         # Happy path, expiração, confirmação
│   ├── slot_concurrency_test.go     # N goroutines → 1 sucesso + N-1 conflito (BLOCKER)
│   └── waitlist_test.go
└── unit/
    ├── reserve_slot_test.go         # Lógica de retry (mock repository)
    └── expiration_job_test.go
```

**Decisão de Estrutura**: Single project, Clean Architecture. Handler chama usecase por interface; usecase chama repository por interface. Inversão de dependência: camadas internas não conhecem pgx/Echo diretamente.

## Tracking de Complexidade

> Nenhuma violação de constituição — seção não aplicável.

---

# Fase 0: Research

> **Saída**: [research.md](./research.md)

**Tarefas de research** (resolvidas inline; formalizadas em research.md):

1. Padrão de UPDATE atômico em PostgreSQL com pgx + sqlc
2. Retry com checagem de `reserved_until` — padrão idiomático Go
3. Job de expiração — goroutine + ticker vs worker externo
4. Fila de espera em PostgreSQL — estratégia de persistência e ativação
5. Log estruturado com slog — campos obrigatórios

---

# Fase 1: Design e Contratos

> **Saídas**: [data-model.md](./data-model.md), [contracts/http-api.md](./contracts/http-api.md), [quickstart.md](./quickstart.md)

### Decisões de Design Chave

#### TryReserve — UPDATE Atômico

```sql
UPDATE slots
SET    status         = 'reserved',
       patient_id     = $1,
       reserved_until = NOW() + INTERVAL '10 minutes',
       updated_at     = NOW()
WHERE  id     = $2
  AND  status = 'available'
RETURNING id;
```

- `rows affected = 1` → sucesso
- `rows affected = 0` → ler `reserved_until` do slot para decidir retry

#### Retry Logic (camada usecase)

```
func reserveWithRetry(ctx, patientID, slotID):
  for attempt := 1; attempt <= 2; attempt++:
    result, err = repo.TryReserve(ctx, patientID, slotID)
    log.Debug("attempt", attempt, "slot_id", slotID, "result", result)
    if err == nil: return result, nil
    if err != ErrSlotUnavailable: return nil, err
    if attempt == 2: return nil, ErrSlotUnavailable
    slot = repo.GetSlot(ctx, slotID)
    if slot.ReservedUntil >= time.Now().UTC():
      return nil, ErrSlotUnavailable  // lock válido — sem retry
    // lock expirado → segunda tentativa
  return nil, ErrSlotUnavailable
```

#### Job de Expiração

```go
func startExpirationJob(ctx context.Context, repo SlotRepository, interval time.Duration):
  ticker := time.NewTicker(interval) // 30s
  defer ticker.Stop()
  for {
    select {
    case <-ticker.C:
      repo.ExpireReservations(ctx, time.Now().UTC())
    case <-ctx.Done():
      return
    }
  }
```

```sql
UPDATE slots
SET    status = 'available', patient_id = NULL, reserved_until = NULL,
       updated_at = NOW()
WHERE  status = 'reserved'
  AND  reserved_until < $1
RETURNING id;
```

#### Fila de Espera — PostgreSQL

Tabela `waitlist_entries`. Quando slot é liberado pelo job de expiração, usecase notifica próximo da fila (via polling ou trigger). Fila em PostgreSQL — sobrevive a restarts (req. explícito do usuário).

---

## Re-verificação da Constitution Check (pós-design)

| # | Princípio | Status |
|---|-----------|--------|
| I | UPDATE atômico sem lock pessimista | ✅ CONFIRMADO — único UPDATE com WHERE status='available' |
| II | UTC obrigatório | ✅ CONFIRMADO — `TIMESTAMPTZ`, `time.Now().UTC()` everywhere |
| III | Testes de concorrência | ✅ PLANEJADOS — `slot_concurrency_test.go` com `-race` |
| IV | Stack canônica | ✅ CONFIRMADO — nenhum componente novo adicionado |
| V | Escopo delimitado | ✅ CONFIRMADO — fila em PostgreSQL, sem novo broker |

**Resultado pós-design**: TODOS OS GATES PASSAM.

---

## Próximo Passo

Executar `/speckit-tasks` para gerar `tasks.md` com lista de tarefas ordenadas e estimadas.
