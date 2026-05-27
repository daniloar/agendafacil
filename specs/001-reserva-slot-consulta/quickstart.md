# Quickstart: Reserva de Slot de Consulta (F01)

**Data**: 2026-05-27 | **Plan**: [plan.md](./plan.md)

---

## Pré-requisitos

- Go 1.22+
- Docker + Docker Compose
- `sqlc`: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- `golang-migrate`: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`

---

## Setup Local

```bash
# 1. Subir infraestrutura
docker compose up -d postgres redis

# 2. Rodar migrações
migrate -path internal/infra/db/migrations \
        -database "postgres://postgres:postgres@localhost:5432/agendafacil?sslmode=disable" up

# 3. Gerar código sqlc
sqlc generate

# 4. Rodar servidor
go run cmd/server/main.go
```

Servidor disponível em `http://localhost:8080`.

---

## Variáveis de Ambiente

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/agendafacil?sslmode=disable
REDIS_URL=redis://localhost:6379
SERVER_PORT=8080
EXPIRATION_INTERVAL=30s
LOG_LEVEL=debug
```

Todas validadas no startup — serviço não inicia se alguma estiver ausente.

---

## Fluxo Básico (curl)

```bash
# 1. Listar slots disponíveis
curl "http://localhost:8080/api/v1/slots?doctor_id=<uuid>&date=2026-05-27"

# 2. Reservar slot
curl -X POST http://localhost:8080/api/v1/reservations \
  -H "Content-Type: application/json" \
  -d '{"slot_id":"<uuid>","patient_id":"<uuid>"}'

# 3. Confirmar reserva (dentro de 15 min)
curl -X POST http://localhost:8080/api/v1/reservations/<slot_id>/confirm
```

---

## Rodar Testes

```bash
# Todos os testes
go test ./...

# Com race detector (obrigatório para PR)
go test -race ./...

# Apenas testes de concorrência
go test -race ./tests/integration/... -run Concurrency

# Coverage
go test -cover ./...
```

---

## Módulo Go

```text
module github.com/agendafacil/agendafacil

require (
    github.com/labstack/echo/v4
    github.com/jackc/pgx/v5
    github.com/golang-migrate/migrate/v4
    github.com/google/uuid
    github.com/stretchr/testify
)
```
