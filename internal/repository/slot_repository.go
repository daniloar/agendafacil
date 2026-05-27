package repository

import (
	"context"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/google/uuid"
)

type SlotRepository interface {
	TryReserveSlot(ctx context.Context, patientID, slotID uuid.UUID) (*domain.Slot, error)
	GetSlot(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
	ExpireReservations(ctx context.Context, now time.Time) ([]uuid.UUID, error)
	ListAvailableSlots(ctx context.Context, doctorID uuid.UUID, dayStart, dayEnd time.Time) ([]*domain.Slot, error)
}
