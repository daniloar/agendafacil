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
