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

type ReservationRepository struct {
	queries *sqlcdb.Queries
}

func NewReservationRepository(pool *pgxpool.Pool) *ReservationRepository {
	return &ReservationRepository{queries: sqlcdb.New(pool)}
}

func (r *ReservationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Reservation, error) {
	row, err := r.queries.GetSlot(ctx, toPgtypeUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSlotNotFound
		}
		return nil, err
	}
	if row.Status != string(domain.StatusReserved) {
		return nil, domain.ErrSlotNotFound
	}
	reservation := &domain.Reservation{
		ID:     row.ID.Bytes,
		SlotID: row.ID.Bytes,
		Status: domain.SlotStatus(row.Status),
	}
	if row.PatientID.Valid {
		reservation.PatientID = row.PatientID.Bytes
	}
	if row.ReservedUntil.Valid {
		reservation.ReservedUntil = row.ReservedUntil.Time.UTC()
	}
	return reservation, nil
}

func (r *ReservationRepository) Create(ctx context.Context, slotID uuid.UUID) (*domain.Appointment, error) {
	row, err := r.queries.CreateAppointment(ctx, toPgtypeUUID(slotID))
	if err != nil {
		return nil, err
	}
	return &domain.Appointment{
		ID:          row.ID.Bytes,
		SlotID:      row.SlotID.Bytes,
		DoctorID:    row.DoctorID.Bytes,
		PatientID:   row.PatientID.Bytes,
		ConfirmedAt: row.ConfirmedAt.Time.UTC(),
		CreatedAt:   row.CreatedAt.Time.UTC(),
	}, nil
}
