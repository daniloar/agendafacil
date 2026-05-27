package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/agendafacil/agendafacil/internal/repository"
)

func StartExpirationJob(ctx context.Context, slotRepo repository.SlotRepository, waitlistRepo repository.WaitlistRepository, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			RunExpirationCycle(ctx, slotRepo, waitlistRepo)
		case <-ctx.Done():
			return
		}
	}
}

func RunExpirationCycle(ctx context.Context, slotRepo repository.SlotRepository, waitlistRepo repository.WaitlistRepository) {
	freed, err := slotRepo.ExpireReservations(ctx, time.Now().UTC())
	if err != nil {
		slog.Error("expire reservations", "error", err)
		return
	}
	for _, slotID := range freed {
		entry, err := waitlistRepo.GetNext(ctx, slotID)
		if err != nil {
			slog.Error("get next waitlist entry", "slot_id", slotID, "error", err)
			continue
		}
		if entry == nil {
			continue
		}
		if err := waitlistRepo.MarkNotified(ctx, entry.ID); err != nil {
			slog.Error("mark waitlist notified", "entry_id", entry.ID, "error", err)
		}
	}
}
