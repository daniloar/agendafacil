package postgres

import (
	"context"
	"errors"

	"github.com/agendafacil/agendafacil/internal/domain"
	sqlcdb "github.com/agendafacil/agendafacil/internal/infra/db/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WaitlistRepository struct {
	queries *sqlcdb.Queries
}

func NewWaitlistRepository(pool *pgxpool.Pool) *WaitlistRepository {
	return &WaitlistRepository{queries: sqlcdb.New(pool)}
}

func (r *WaitlistRepository) Add(ctx context.Context, slotID, patientID uuid.UUID) (*domain.WaitlistEntry, error) {
	row, err := r.queries.AddWaitlistEntry(ctx, sqlcdb.AddWaitlistEntryParams{
		SlotID:    toPgtypeUUID(slotID),
		PatientID: toPgtypeUUID(patientID),
	})
	if err != nil {
		return nil, err
	}
	entry := &domain.WaitlistEntry{
		ID:        row.ID.Bytes,
		SlotID:    row.SlotID.Bytes,
		PatientID: row.PatientID.Bytes,
		CreatedAt: row.CreatedAt.Time.UTC(),
	}
	if row.NotifiedAt.Valid {
		t := row.NotifiedAt.Time.UTC()
		entry.NotifiedAt = &t
	}
	return entry, nil
}

func (r *WaitlistRepository) GetNext(ctx context.Context, slotID uuid.UUID) (*domain.WaitlistEntry, error) {
	row, err := r.queries.GetNextWaitlistEntry(ctx, toPgtypeUUID(slotID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	entry := &domain.WaitlistEntry{
		ID:        row.ID.Bytes,
		SlotID:    row.SlotID.Bytes,
		PatientID: row.PatientID.Bytes,
		CreatedAt: row.CreatedAt.Time.UTC(),
	}
	if row.NotifiedAt.Valid {
		t := row.NotifiedAt.Time.UTC()
		entry.NotifiedAt = &t
	}
	return entry, nil
}

func (r *WaitlistRepository) MarkNotified(ctx context.Context, entryID uuid.UUID) error {
	return r.queries.MarkWaitlistNotified(ctx, toPgtypeUUID(entryID))
}
