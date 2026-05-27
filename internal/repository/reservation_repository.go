package repository

import (
	"context"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/google/uuid"
)

type ReservationRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error)
	Create(ctx context.Context, slotID uuid.UUID) (*domain.Appointment, error)
}
