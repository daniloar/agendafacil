//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	dbpkg "github.com/agendafacil/agendafacil/internal/infra/db"
	"github.com/agendafacil/agendafacil/internal/repository/postgres"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWaitlist_FIFONotification(t *testing.T) {
	pool, err := dbpkg.NewPool(dbURL(t))
	require.NoError(t, err)
	defer pool.Close()

	slotRepo := postgres.NewSlotRepository(pool)
	waitlistRepo := postgres.NewWaitlistRepository(pool)

	doctorID := uuid.New()
	patientA := uuid.New()
	patientB := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()
	expiredUntil := now.Add(-1 * time.Minute)

	_, err = pool.Exec(context.Background(),
		`INSERT INTO slots (id, doctor_id, starts_at, ends_at, status, patient_id, reserved_until)
		 VALUES ($1, $2, $3, $4, 'reserved', $5, $6)`,
		slotID, doctorID, now.Add(time.Hour), now.Add(2*time.Hour), patientA, expiredUntil,
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM waitlist_entries WHERE slot_id = $1`, slotID)
		pool.Exec(context.Background(), `DELETE FROM slots WHERE id = $1`, slotID)
	})

	_, err = waitlistRepo.Add(context.Background(), slotID, patientA)
	require.NoError(t, err)
	_, err = waitlistRepo.Add(context.Background(), slotID, patientB)
	require.NoError(t, err)

	usecase.RunExpirationCycle(context.Background(), slotRepo, waitlistRepo)

	// First entry (patientA) should be notified
	entry, err := waitlistRepo.GetNext(context.Background(), slotID)
	require.NoError(t, err)
	// GetNext returns entries where notified_at IS NULL, so next should be patientB
	if entry != nil {
		assert.Equal(t, patientB, entry.PatientID)
	}
}
