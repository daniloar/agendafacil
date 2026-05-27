package domain

import (
	"time"

	"github.com/google/uuid"
)

type Reservation struct {
	ID            uuid.UUID
	SlotID        uuid.UUID
	PatientID     uuid.UUID
	ReservedUntil time.Time
	Status        SlotStatus
}
