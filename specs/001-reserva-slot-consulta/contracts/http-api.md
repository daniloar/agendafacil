# Contratos HTTP: Reserva de Slot de Consulta (F01)

**Data**: 2026-05-27 | **Plan**: [../plan.md](../plan.md)

Base URL: `/api/v1`

Todos os timestamps em ISO 8601 UTC (`2026-05-27T14:00:00Z`).

---

## POST /reservations

Reserva um slot por 10 minutos (soft lock).

**Request**:
```json
{
  "slot_id":    "uuid",
  "patient_id": "uuid"
}
```

**Response 201**:
```json
{
  "reservation_id":  "uuid",
  "slot_id":         "uuid",
  "patient_id":      "uuid",
  "reserved_until":  "2026-05-27T14:15:00Z",
  "status":          "reserved"
}
```

**Response 409 — slot indisponível**:
```json
{
  "error":   "slot_unavailable",
  "message": "O slot selecionado não está disponível."
}
```

**Response 404 — slot não encontrado**:
```json
{
  "error":   "slot_not_found",
  "message": "Slot não encontrado."
}
```

**Response 422 — payload inválido**:
```json
{
  "error":  "validation_error",
  "fields": ["slot_id", "patient_id"]
}
```

---

## POST /reservations/:id/confirm

Confirma uma reserva dentro do prazo de 10 minutos.

**Path params**: `id` — UUID da reserva (= slot_id)

**Request**: body vazio

**Response 200**:
```json
{
  "appointment_id": "uuid",
  "slot_id":        "uuid",
  "patient_id":     "uuid",
  "doctor_id":      "uuid",
  "confirmed_at":   "2026-05-27T14:08:00Z",
  "status":         "confirmed"
}
```

**Response 410 — reserva expirada**:
```json
{
  "error":   "reservation_expired",
  "message": "O prazo de confirmação expirou. Tente novamente."
}
```

**Response 404 — reserva não encontrada**:
```json
{
  "error":   "reservation_not_found",
  "message": "Reserva não encontrada."
}
```

---

## GET /slots

Lista slots disponíveis de um médico para uma data.

**Query params**:
- `doctor_id` (UUID, obrigatório)
- `date` (string `YYYY-MM-DD`, obrigatório)

**Response 200**:
```json
{
  "slots": [
    {
      "id":        "uuid",
      "doctor_id": "uuid",
      "starts_at": "2026-05-27T14:00:00Z",
      "ends_at":   "2026-05-27T14:30:00Z",
      "status":    "available"
    }
  ]
}
```

---

## Códigos de Erro Padronizados

| HTTP | `error` key | Situação |
|------|-------------|----------|
| 409 | `slot_unavailable` | Slot já reservado/confirmado |
| 410 | `reservation_expired` | Prazo de 10 min expirou |
| 404 | `slot_not_found` | Slot não existe |
| 404 | `reservation_not_found` | Reserva não existe |
| 422 | `validation_error` | Payload inválido |
| 500 | `internal_error` | Erro inesperado (log server-side) |

Todos os erros incluem `request_id` no header `X-Request-ID`.
