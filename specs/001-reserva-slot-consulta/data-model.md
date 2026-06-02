# Modelo de Dados: Reserva de Slot de Consulta (F01)

**Data**: 2026-05-27 | **Plan**: [plan.md](./plan.md)

---

## Entidades

### Slot (`slots`)

Representa um horário disponível na agenda de um médico.

```sql
CREATE TABLE slots (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    doctor_id      UUID        NOT NULL,
    starts_at      TIMESTAMPTZ NOT NULL,
    ends_at        TIMESTAMPTZ NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'available'
                               CHECK (status IN ('available', 'reserved', 'confirmed')),
    patient_id     UUID,
    reserved_until TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT slots_no_overlap
        EXCLUDE USING gist (doctor_id WITH =, tstzrange(starts_at, ends_at) WITH &&)
        WHERE (status = 'confirmed')
);

CREATE INDEX idx_slots_doctor_date
    ON slots (doctor_id, starts_at)
    WHERE status = 'available';

CREATE INDEX idx_slots_expired_reserved
    ON slots (reserved_until)
    WHERE status = 'reserved';
```

**Transições de estado**:
```
available → reserved    (TryReserve: UPDATE atômico)
reserved  → confirmed   (ConfirmReservation: dentro de 10 min)
reserved  → available   (ExpirationJob: reserved_until < now)
```

**Invariantes**:
- `patient_id` e `reserved_until` DEVEM ser NULL quando `status = 'available'`.
- `reserved_until` DEVE ser `starts_at - created_at + 10 min` quando `status = 'reserved'`.
- Um médico NUNCA pode ter dois slots `confirmed` com intervalos sobrepostos (CONSTRAINT gist).

---

### Agendamento (`appointments`)

Registro permanente criado após confirmação bem-sucedida.

```sql
CREATE TABLE appointments (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id      UUID        NOT NULL UNIQUE REFERENCES slots(id),
    doctor_id    UUID        NOT NULL,
    patient_id   UUID        NOT NULL,
    confirmed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_appointments_patient ON appointments (patient_id);
CREATE INDEX idx_appointments_doctor  ON appointments (doctor_id, confirmed_at);
```

**Restrição crítica**: `slot_id UNIQUE` — impossível dois agendamentos para o mesmo slot (FR-008, SC-001).

---

### Fila de Espera (`waitlist_entries`)

Persistida em PostgreSQL — sobrevive a restarts.

```sql
CREATE TABLE waitlist_entries (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id     UUID        NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
    patient_id  UUID        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notified_at TIMESTAMPTZ,
    UNIQUE (slot_id, patient_id)
);

CREATE INDEX idx_waitlist_slot_created
    ON waitlist_entries (slot_id, created_at)
    WHERE notified_at IS NULL;
```

**Fluxo**: FIFO por `created_at`; `notified_at` marcado quando slot é oferecido ao paciente.

---

## Entidades de Domínio (Go)

```go
// internal/domain/slot.go
type SlotStatus string

const (
    StatusAvailable SlotStatus = "available"
    StatusReserved  SlotStatus = "reserved"
    StatusConfirmed SlotStatus = "confirmed"
)

type Slot struct {
    ID            uuid.UUID
    DoctorID      uuid.UUID
    StartsAt      time.Time  // UTC
    EndsAt        time.Time  // UTC
    Status        SlotStatus
    PatientID     *uuid.UUID
    ReservedUntil *time.Time // UTC
    CreatedAt     time.Time  // UTC
    UpdatedAt     time.Time  // UTC
}

func (s *Slot) IsLockValid(now time.Time) bool {
    return s.ReservedUntil != nil && !s.ReservedUntil.Before(now.UTC())
}
```

```go
// internal/domain/errors.go
var (
    ErrSlotUnavailable    = errors.New("slot unavailable")
    ErrReservationExpired = errors.New("reservation expired")
    ErrSlotNotFound       = errors.New("slot not found")
)
```

---

## Regras de Validação

| Campo | Regra |
|-------|-------|
| `starts_at` | < `ends_at`; UTC |
| `reserved_until` | `time.Now().UTC() + 10min`; UTC |
| `status` | enum: `available`, `reserved`, `confirmed` |
| `doctor_id` / `patient_id` | UUID válido; não nulo |
| Todos os timestamps | UTC (`TIMESTAMPTZ` no banco, `.UTC()` em Go) |
