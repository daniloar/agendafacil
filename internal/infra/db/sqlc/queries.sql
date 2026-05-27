-- name: TryReserveSlot :one
UPDATE slots
SET    status         = 'reserved',
       patient_id     = @patient_id,
       reserved_until = NOW() + INTERVAL '15 minutes',
       updated_at     = NOW()
WHERE  id     = @id
  AND  status = 'available'
RETURNING id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until, created_at, updated_at;

-- name: GetSlot :one
SELECT id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until, created_at, updated_at
FROM   slots
WHERE  id = @id;

-- name: ExpireReservations :many
UPDATE slots
SET    status         = 'available',
       patient_id     = NULL,
       reserved_until = NULL,
       updated_at     = NOW()
WHERE  status         = 'reserved'
  AND  reserved_until < @now
RETURNING id;

-- name: ListAvailableSlots :many
SELECT id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until, created_at, updated_at
FROM   slots
WHERE  doctor_id = @doctor_id
  AND  starts_at >= @day_start
  AND  starts_at <  @day_end
  AND  status    = 'available'
ORDER  BY starts_at;

-- name: ConfirmSlot :one
UPDATE slots
SET    status     = 'confirmed',
       updated_at = NOW()
WHERE  id            = @id
  AND  status        = 'reserved'
  AND  reserved_until >= NOW()
RETURNING id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until, created_at, updated_at;

-- name: CreateAppointment :one
INSERT INTO appointments (slot_id, doctor_id, patient_id)
SELECT s.id, s.doctor_id, s.patient_id
FROM   slots s
WHERE  s.id = @slot_id
RETURNING id, slot_id, doctor_id, patient_id, confirmed_at, created_at;

-- name: AddWaitlistEntry :one
INSERT INTO waitlist_entries (slot_id, patient_id)
VALUES (@slot_id, @patient_id)
ON CONFLICT (slot_id, patient_id) DO NOTHING
RETURNING id, slot_id, patient_id, created_at, notified_at;

-- name: GetNextWaitlistEntry :one
SELECT id, slot_id, patient_id, created_at, notified_at
FROM   waitlist_entries
WHERE  slot_id     = @slot_id
  AND  notified_at IS NULL
ORDER  BY created_at
LIMIT  1;

-- name: MarkWaitlistNotified :exec
UPDATE waitlist_entries
SET    notified_at = NOW()
WHERE  id = @id;
