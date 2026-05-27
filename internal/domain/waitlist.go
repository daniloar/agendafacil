package domain

import (
	"time"

	"github.com/google/uuid"
)

type WaitlistEntry struct {
	ID         uuid.UUID
	SlotID     uuid.UUID
	PatientID  uuid.UUID
	CreatedAt  time.Time
	NotifiedAt *time.Time
}
