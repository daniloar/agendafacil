package domain

import "errors"

var (
	ErrSlotUnavailable    = errors.New("slot unavailable")
	ErrReservationExpired = errors.New("reservation expired")
	ErrSlotNotFound       = errors.New("slot not found")
)
