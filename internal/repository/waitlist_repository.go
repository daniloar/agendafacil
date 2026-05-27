package repository

import (
	"context"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/google/uuid"
)

type WaitlistRepository interface {
	Add(ctx context.Context, slotID, patientID uuid.UUID) (*domain.WaitlistEntry, error)
	GetNext(ctx context.Context, slotID uuid.UUID) (*domain.WaitlistEntry, error)
	MarkNotified(ctx context.Context, entryID uuid.UUID) error
}
