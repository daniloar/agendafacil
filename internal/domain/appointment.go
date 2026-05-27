package domain

import (
	"time"

	"github.com/google/uuid"
)

type Appointment struct {
	ID          uuid.UUID
	SlotID      uuid.UUID
	DoctorID    uuid.UUID
	PatientID   uuid.UUID
	ConfirmedAt time.Time
	CreatedAt   time.Time
}
