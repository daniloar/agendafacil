package usecase

import (
	"context"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/agendafacil/agendafacil/internal/repository/postgres"
	"github.com/google/uuid"
)

type ConfirmReservation struct {
	slotRepo    *postgres.SlotRepository
	reservation *postgres.ReservationRepository
}

func NewConfirmReservation(slotRepo *postgres.SlotRepository, reservationRepo *postgres.ReservationRepository) *ConfirmReservation {
	return &ConfirmReservation{slotRepo: slotRepo, reservation: reservationRepo}
}

func (uc *ConfirmReservation) Execute(ctx context.Context, slotID uuid.UUID) (*domain.Appointment, error) {
	_, err := uc.slotRepo.ConfirmSlot(ctx, slotID)
	if err != nil {
		return nil, err
	}
	appointment, err := uc.reservation.Create(ctx, slotID)
	if err != nil {
		return nil, err
	}
	return appointment, nil
}
