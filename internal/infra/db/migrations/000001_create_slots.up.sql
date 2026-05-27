CREATE EXTENSION IF NOT EXISTS btree_gist;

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
