package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/agendafacil/agendafacil/internal/repository"
	"github.com/google/uuid"
)

type ReserveSlot struct {
	repo repository.SlotRepository
}

func NewReserveSlot(repo repository.SlotRepository) *ReserveSlot {
	return &ReserveSlot{repo: repo}
}

func (uc *ReserveSlot) Execute(ctx context.Context, patientID, slotID uuid.UUID) (*domain.Slot, error) {
	for attempt := 1; attempt <= 2; attempt++ {
		slot, err := uc.repo.TryReserveSlot(ctx, patientID, slotID)
		slog.Debug("reserve attempt",
			"attempt", attempt,
			"slot_id", slotID,
			"patient_id", patientID,
			"result", errString(err),
		)
		if err == nil {
			return slot, nil
		}
		if err != domain.ErrSlotUnavailable {
			return nil, err
		}
		if attempt == 2 {
			return nil, domain.ErrSlotUnavailable
		}
		// Check if lock is still valid before retrying
		current, getErr := uc.repo.GetSlot(ctx, slotID)
		if getErr != nil {
			return nil, getErr
		}
		if current.IsLockValid(time.Now().UTC()) {
			slog.Debug("lock still valid, no retry",
				"slot_id", slotID,
				"reserved_until", current.ReservedUntil,
			)
			return nil, domain.ErrSlotUnavailable
		}
		// Lock expired — second attempt
	}
	return nil, domain.ErrSlotUnavailable
}

func errString(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
