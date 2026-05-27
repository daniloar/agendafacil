//go:build integration

package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	dbpkg "github.com/agendafacil/agendafacil/internal/infra/db"
	"github.com/agendafacil/agendafacil/internal/repository/postgres"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dbURL(t *testing.T) string {
	t.Helper()
	u := os.Getenv("TEST_DATABASE_URL")
	if u == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	return u
}

func TestSlotReserve_HappyPath(t *testing.T) {
	pool, err := dbpkg.NewPool(dbURL(t))
	require.NoError(t, err)
	defer pool.Close()

	slotRepo := postgres.NewSlotRepository(pool)
	reservationRepo := postgres.NewReservationRepository(pool)

	doctorID := uuid.New()
	patientID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()

	// Insert a test slot directly
	_, err = pool.Exec(context.Background(),
		`INSERT INTO slots (id, doctor_id, starts_at, ends_at, status) VALUES ($1, $2, $3, $4, 'available')`,
		slotID, doctorID, now.Add(time.Hour), now.Add(2*time.Hour),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM slots WHERE id = $1`, slotID)
	})

	uc := usecase.NewReserveSlot(slotRepo)
	slot, err := uc.Execute(context.Background(), patientID, slotID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusReserved, slot.Status)
	assert.NotNil(t, slot.ReservedUntil)

	// Second reservation should fail
	_, err = uc.Execute(context.Background(), uuid.New(), slotID)
	assert.ErrorIs(t, err, domain.ErrSlotUnavailable)

	// Confirm
	confirmUC := usecase.NewConfirmReservation(slotRepo, reservationRepo)
	appt, err := confirmUC.Execute(context.Background(), slotID)
	require.NoError(t, err)
	assert.Equal(t, slotID, appt.SlotID)
}

func TestSlotExpiration_ReturnsToAvailable(t *testing.T) {
	pool, err := dbpkg.NewPool(dbURL(t))
	require.NoError(t, err)
	defer pool.Close()

	slotRepo := postgres.NewSlotRepository(pool)
	waitlistRepo := postgres.NewWaitlistRepository(pool)

	doctorID := uuid.New()
	patientID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()
	expiredUntil := now.Add(-1 * time.Minute)

	_, err = pool.Exec(context.Background(),
		`INSERT INTO slots (id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until)
		 VALUES ($1, $2, $3, $4, 'reserved', $5, $6)`,
		slotID, doctorID, now.Add(time.Hour), now.Add(2*time.Hour), patientID, expiredUntil,
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM slots WHERE id = $1`, slotID)
	})

	usecase.RunExpirationCycle(context.Background(), slotRepo, waitlistRepo)

	slot, err := slotRepo.GetSlot(context.Background(), slotID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAvailable, slot.Status)
}
