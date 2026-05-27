package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockSlotRepo struct {
	mock.Mock
}

func (m *mockSlotRepo) TryReserveSlot(ctx context.Context, patientID, slotID uuid.UUID) (*domain.Slot, error) {
	args := m.Called(ctx, patientID, slotID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Slot), args.Error(1)
}

func (m *mockSlotRepo) GetSlot(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Slot), args.Error(1)
}

func (m *mockSlotRepo) ExpireReservations(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	args := m.Called(ctx, now)
	return args.Get(0).([]uuid.UUID), args.Error(1)
}

func (m *mockSlotRepo) ListAvailableSlots(ctx context.Context, doctorID uuid.UUID, dayStart, dayEnd time.Time) ([]*domain.Slot, error) {
	args := m.Called(ctx, doctorID, dayStart, dayEnd)
	return args.Get(0).([]*domain.Slot), args.Error(1)
}

func TestReserveSlot_FirstAttemptSuccess(t *testing.T) {
	repo := &mockSlotRepo{}
	slotID := uuid.New()
	patientID := uuid.New()
	expected := &domain.Slot{ID: slotID, Status: domain.StatusReserved}

	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(expected, nil).Once()

	uc := usecase.NewReserveSlot(repo)
	slot, err := uc.Execute(context.Background(), patientID, slotID)

	assert.NoError(t, err)
	assert.Equal(t, expected, slot)
	repo.AssertExpectations(t)
}

func TestReserveSlot_LockExpired_RetrySucceeds(t *testing.T) {
	repo := &mockSlotRepo{}
	slotID := uuid.New()
	patientID := uuid.New()

	expiredTime := time.Now().UTC().Add(-1 * time.Minute)
	expiredSlot := &domain.Slot{ID: slotID, Status: domain.StatusReserved, ReservedUntil: &expiredTime}
	expected := &domain.Slot{ID: slotID, Status: domain.StatusReserved}

	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(nil, domain.ErrSlotUnavailable).Once()
	repo.On("GetSlot", mock.Anything, slotID).Return(expiredSlot, nil).Once()
	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(expected, nil).Once()

	uc := usecase.NewReserveSlot(repo)
	slot, err := uc.Execute(context.Background(), patientID, slotID)

	assert.NoError(t, err)
	assert.Equal(t, expected, slot)
	repo.AssertExpectations(t)
}

func TestReserveSlot_LockValid_NoRetry(t *testing.T) {
	repo := &mockSlotRepo{}
	slotID := uuid.New()
	patientID := uuid.New()

	validTime := time.Now().UTC().Add(10 * time.Minute)
	lockedSlot := &domain.Slot{ID: slotID, Status: domain.StatusReserved, ReservedUntil: &validTime}

	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(nil, domain.ErrSlotUnavailable).Once()
	repo.On("GetSlot", mock.Anything, slotID).Return(lockedSlot, nil).Once()

	uc := usecase.NewReserveSlot(repo)
	_, err := uc.Execute(context.Background(), patientID, slotID)

	assert.True(t, errors.Is(err, domain.ErrSlotUnavailable))
	repo.AssertExpectations(t)
}

func TestReserveSlot_BothAttemptsFail(t *testing.T) {
	repo := &mockSlotRepo{}
	slotID := uuid.New()
	patientID := uuid.New()

	expiredTime := time.Now().UTC().Add(-1 * time.Minute)
	expiredSlot := &domain.Slot{ID: slotID, ReservedUntil: &expiredTime}

	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(nil, domain.ErrSlotUnavailable).Once()
	repo.On("GetSlot", mock.Anything, slotID).Return(expiredSlot, nil).Once()
	repo.On("TryReserveSlot", mock.Anything, patientID, slotID).Return(nil, domain.ErrSlotUnavailable).Once()

	uc := usecase.NewReserveSlot(repo)
	_, err := uc.Execute(context.Background(), patientID, slotID)

	assert.True(t, errors.Is(err, domain.ErrSlotUnavailable))
	repo.AssertExpectations(t)
}
