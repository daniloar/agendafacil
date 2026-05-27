package domain

import (
	"time"

	"github.com/google/uuid"
)

type SlotStatus string

const (
	StatusAvailable SlotStatus = "available"
	StatusReserved  SlotStatus = "reserved"
	StatusConfirmed SlotStatus = "confirmed"
)

type Slot struct {
	ID            uuid.UUID
	DoctorID      uuid.UUID
	StartsAt      time.Time
	EndsAt        time.Time
	Status        SlotStatus
	PatientID     *uuid.UUID
	ReservedUntil *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (s *Slot) IsLockValid(now time.Time) bool {
	return s.ReservedUntil != nil && !s.ReservedUntil.Before(now.UTC())
}
