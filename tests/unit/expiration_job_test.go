package unit_test

import (
	"context"
	"testing"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type mockWaitlistRepo struct {
	mock.Mock
}

func (m *mockWaitlistRepo) Add(ctx context.Context, slotID, patientID uuid.UUID) (*domain.WaitlistEntry, error) {
	args := m.Called(ctx, slotID, patientID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WaitlistEntry), args.Error(1)
}

func (m *mockWaitlistRepo) GetNext(ctx context.Context, slotID uuid.UUID) (*domain.WaitlistEntry, error) {
	args := m.Called(ctx, slotID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WaitlistEntry), args.Error(1)
}

func (m *mockWaitlistRepo) MarkNotified(ctx context.Context, entryID uuid.UUID) error {
	args := m.Called(ctx, entryID)
	return args.Error(0)
}

func TestExpirationJob_ExpireAndNotify(t *testing.T) {
	slotRepo := &mockSlotRepo{}
	waitlistRepo := &mockWaitlistRepo{}

	slotID := uuid.New()
	entryID := uuid.New()
	patientID := uuid.New()

	freed := []uuid.UUID{slotID}
	entry := &domain.WaitlistEntry{ID: entryID, SlotID: slotID, PatientID: patientID}

	slotRepo.On("ExpireReservations", mock.Anything, mock.AnythingOfType("time.Time")).Return(freed, nil).Once()
	waitlistRepo.On("GetNext", mock.Anything, slotID).Return(entry, nil).Once()
	waitlistRepo.On("MarkNotified", mock.Anything, entryID).Return(nil).Once()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately so job exits after first tick

	// Run one expiration cycle directly (not via ticker)
	usecase.RunExpirationCycle(ctx, slotRepo, waitlistRepo)

	slotRepo.AssertExpectations(t)
	waitlistRepo.AssertExpectations(t)
}

func TestExpirationJob_NoWaitlistEntry(t *testing.T) {
	slotRepo := &mockSlotRepo{}
	waitlistRepo := &mockWaitlistRepo{}

	slotID := uuid.New()
	freed := []uuid.UUID{slotID}

	slotRepo.On("ExpireReservations", mock.Anything, mock.AnythingOfType("time.Time")).Return(freed, nil).Once()
	waitlistRepo.On("GetNext", mock.Anything, slotID).Return(nil, nil).Once()

	usecase.RunExpirationCycle(context.Background(), slotRepo, waitlistRepo)

	slotRepo.AssertExpectations(t)
	waitlistRepo.AssertExpectations(t)
}

// Ensure time import is used
var _ = time.Now
