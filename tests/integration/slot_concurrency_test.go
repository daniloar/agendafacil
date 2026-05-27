//go:build integration

package integration_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	dbpkg "github.com/agendafacil/agendafacil/internal/infra/db"
	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/agendafacil/agendafacil/internal/repository/postgres"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlotConcurrency_OnlyOneReservation(t *testing.T) {
	pool, err := dbpkg.NewPool(dbURL(t))
	require.NoError(t, err)
	defer pool.Close()

	slotRepo := postgres.NewSlotRepository(pool)

	doctorID := uuid.New()
	slotID := uuid.New()
	now := time.Now().UTC()

	_, err = pool.Exec(context.Background(),
		`INSERT INTO slots (id, doctor_id, starts_at, ends_at, status) VALUES ($1, $2, $3, $4, 'available')`,
		slotID, doctorID, now.Add(time.Hour), now.Add(2*time.Hour),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM slots WHERE id = $1`, slotID)
	})

	const N = 10
	var successes atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			uc := usecase.NewReserveSlot(slotRepo)
			_, err := uc.Execute(context.Background(), uuid.New(), slotID)
			if err == nil {
				successes.Add(1)
			} else {
				assert.ErrorIs(t, err, domain.ErrSlotUnavailable)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), successes.Load(), "exactly one goroutine should succeed")
}
