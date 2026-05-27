package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	sqlcdb "github.com/agendafacil/agendafacil/internal/infra/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SlotRepository struct {
	queries *sqlcdb.Queries
}

func NewSlotRepository(pool *pgxpool.Pool) *SlotRepository {
	return &SlotRepository{queries: sqlcdb.New(pool)}
}

func (r *SlotRepository) TryReserveSlot(ctx context.Context, patientID, slotID uuid.UUID) (*domain.Slot, error) {
	row, err := r.queries.TryReserveSlot(ctx, sqlcdb.TryReserveSlotParams{
		PatientID: toPgtypeUUID(patientID),
		ID:        toPgtypeUUID(slotID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSlotUnavailable
		}
		return nil, err
	}
	return rowToSlot(row), nil
}

func (r *SlotRepository) GetSlot(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	row, err := r.queries.GetSlot(ctx, toPgtypeUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSlotNotFound
		}
		return nil, err
	}
	return rowToSlot(row), nil
}

func (r *SlotRepository) ExpireReservations(ctx context.Context, now time.Time) ([]uuid.UUID, error) {
	rows, err := r.queries.ExpireReservations(ctx, pgtype.Timestamptz{Time: now.UTC(), Valid: true})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row.Valid {
			ids = append(ids, uuid.UUID(row.Bytes))
		}
	}
	return ids, nil
}

func (r *SlotRepository) ListAvailableSlots(ctx context.Context, doctorID uuid.UUID, dayStart, dayEnd time.Time) ([]*domain.Slot, error) {
	rows, err := r.queries.ListAvailableSlots(ctx, sqlcdb.ListAvailableSlotsParams{
		DoctorID: toPgtypeUUID(doctorID),
		DayStart: pgtype.Timestamptz{Time: dayStart.UTC(), Valid: true},
		DayEnd:   pgtype.Timestamptz{Time: dayEnd.UTC(), Valid: true},
	})
	if err != nil {
		return nil, err
	}
	slots := make([]*domain.Slot, len(rows))
	for i, row := range rows {
		slots[i] = rowToSlot(row)
	}
	return slots, nil
}

func (r *SlotRepository) ConfirmSlot(ctx context.Context, slotID uuid.UUID) (*domain.Slot, error) {
	row, err := r.queries.ConfirmSlot(ctx, toPgtypeUUID(slotID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrReservationExpired
		}
		return nil, err
	}
	return rowToSlot(row), nil
}

func rowToSlot(row sqlcdb.Slot) *domain.Slot {
	s := &domain.Slot{
		ID:        uuid.UUID(row.ID.Bytes),
		DoctorID:  uuid.UUID(row.DoctorID.Bytes),
		StartsAt:  row.StartsAt.Time.UTC(),
		EndsAt:    row.EndsAt.Time.UTC(),
		Status:    domain.SlotStatus(row.Status),
		CreatedAt: row.CreatedAt.Time.UTC(),
		UpdatedAt: row.UpdatedAt.Time.UTC(),
	}
	if row.PatientID.Valid {
		id := uuid.UUID(row.PatientID.Bytes)
		s.PatientID = &id
	}
	if row.ReservedUntil.Valid {
		t := row.ReservedUntil.Time.UTC()
		s.ReservedUntil = &t
	}
	return s
}

func toPgtypeUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}
