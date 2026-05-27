# Research: Reserva de Slot de Consulta (F01)

**Data**: 2026-05-27 | **Plan**: [plan.md](./plan.md)

---

## 1. UPDATE Atômico com pgx + sqlc

**Decisão**: `UPDATE ... WHERE status = 'available' RETURNING id` — checar `CommandTag.RowsAffected()`.

**Justificativa**: Uma única instrução DML com predicado na condição de corrida garante atomicidade sem transação explícita de múltiplos statements. PostgreSQL garante que apenas uma das N requisições concorrentes verá `status = 'available'` e aplicará o UPDATE; as demais encontrarão `0 rows affected`.

**Alternativas consideradas**:
- `SELECT FOR UPDATE` — proibido pela Constituição (lock pessimista, gargalo em alta concorrência).
- Transação explícita `BEGIN; SELECT; UPDATE; COMMIT` — proibida (transação longa, lock de linha).
- Redis SETNX como lock distribuído — não substitui o commit atômico no PostgreSQL (Constituição I).

**Como usar com sqlc**:
```sql
-- name: TryReserveSlot :one
UPDATE slots
SET    status         = 'reserved',
       patient_id     = @patient_id,
       reserved_until = NOW() + INTERVAL '15 minutes',
       updated_at     = NOW()
WHERE  id     = @slot_id
  AND  status = 'available'
RETURNING *;
```
`sqlc` gera `TryReserveSlot(ctx, params)` retornando `(Slot, error)`. Quando `0 rows affected`, pgx retorna `pgx.ErrNoRows` — mapear para `ErrSlotUnavailable`.

---

## 2. Retry com Checagem de `reserved_until`

**Decisão**: Máximo 2 tentativas; segunda tentativa só se `reserved_until < now.UTC()`.

**Justificativa**: Evita retry desnecessário quando lock ainda é válido (desperdiça round-trip e não altera resultado). Limitar a 2 tentativas previne storm de retries em race condition real.

**Padrão idiomático Go**:
```go
for attempt := 1; attempt <= maxAttempts; attempt++ {
    res, err := repo.TryReserveSlot(ctx, params)
    if err == nil {
        return res, nil
    }
    if !errors.Is(err, ErrSlotUnavailable) {
        return nil, err
    }
    if attempt == maxAttempts {
        break
    }
    slot, fetchErr := repo.GetSlot(ctx, params.SlotID)
    if fetchErr != nil {
        return nil, fetchErr
    }
    if !slot.ReservedUntil.Time.Before(time.Now().UTC()) {
        return nil, ErrSlotUnavailable
    }
    // lock expirado — próxima iteração tenta novamente
}
return nil, ErrSlotUnavailable
```

**Log estruturado obrigatório** (FR-007c):
```go
slog.DebugContext(ctx, "reserve_attempt",
    "attempt", attempt,
    "slot_id", params.SlotID,
    "reserved_until", slot.ReservedUntil,
    "result", err,
)
```

---

## 3. Job de Expiração — Goroutine + Ticker

**Decisão**: Goroutine única com `time.NewTicker(30s)`, lifecycle amarrado ao `context.Context` do servidor.

**Justificativa**: Ticker de 30s garante liberação dentro de 60s (SC-003: `reserved_until` de 15 min + até 30s de lag do ticker = máximo 15min30s). Goroutine com ctx cancelável é idiomático Go, sem dependência externa, zero overhead operacional.

**Alternativas consideradas**:
- Worker externo (cron, Celery-like) — over-engineering para este escopo; introduz novo componente (viola Constituição IV).
- pg_cron — extensão PostgreSQL; adiciona dependência de infra.
- Canal de notificação por `LISTEN/NOTIFY` — válido mas complexidade maior; reservado para otimização futura.

**Startup no main.go**:
```go
go expiration.StartJob(ctx, slotRepo, 30*time.Second)
```

**Query de expiração**:
```sql
-- name: ExpireReservations :many
UPDATE slots
SET    status = 'available', patient_id = NULL, reserved_until = NULL,
       updated_at = NOW()
WHERE  status = 'reserved'
  AND  reserved_until < @now
RETURNING id;
```

---

## 4. Fila de Espera — PostgreSQL

**Decisão**: Tabela `waitlist_entries` com `created_at` para ordenação FIFO. Ativação via polling no job de expiração (ao liberar slot, notificar próximo da fila).

**Justificativa**: PostgreSQL sobrevive a restarts (requisito explícito). Redis é volátil por padrão — fila perdida em restart perderia posição de pacientes na fila, o que é inaceitável.

**Alternativas consideradas**:
- Redis List — descartada (não sobrevive a restarts sem persistência RDB/AOF configurada; adiciona complexidade operacional).
- Tabela + `LISTEN/NOTIFY` — melhor latência, mas complexidade extra; pode ser evolução futura.

**Schema**:
```sql
CREATE TABLE waitlist_entries (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id     UUID        NOT NULL REFERENCES slots(id),
    patient_id  UUID        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notified_at TIMESTAMPTZ,
    UNIQUE (slot_id, patient_id)
);
```

**Fluxo**: job de expiração libera slot → chama `waitlist_repo.GetNext(ctx, slotID)` → se existe entrada, cria reserva automática ou notifica paciente.

---

## 5. Log Estruturado com slog

**Decisão**: `slog` (stdlib Go 1.21+), handler JSON, campos obrigatórios: `request_id`, `slot_id`, `patient_id`, `attempt`, `reserved_until`, `result`.

**Justificativa**: `slog` é stdlib desde Go 1.21 — zero dependência extra. JSON handler compatível com qualquer stack de observabilidade (Loki, CloudWatch, Datadog).

**Setup**:
```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelDebug,
}))
slog.SetDefault(logger)
```

**Middleware de request_id**:
```go
func RequestIDMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        id := uuid.New().String()
        c.Set("request_id", id)
        ctx := context.WithValue(c.Request().Context(), requestIDKey, id)
        c.SetRequest(c.Request().WithContext(ctx))
        return next(c)
    }
}
```
