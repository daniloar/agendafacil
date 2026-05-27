package handler

import (
	"net/http"
	"time"

	"github.com/agendafacil/agendafacil/internal/repository"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type SlotsHandler struct {
	repo repository.SlotRepository
}

func NewSlotsHandler(repo repository.SlotRepository) *SlotsHandler {
	return &SlotsHandler{repo: repo}
}

func (h *SlotsHandler) Handle(c echo.Context) error {
	doctorID, err := uuid.Parse(c.QueryParam("doctor_id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation_error",
			"fields": []string{"doctor_id"},
		})
	}

	dateStr := c.QueryParam("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation_error",
			"fields": []string{"date"},
		})
	}

	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	slots, err := h.repo.ListAvailableSlots(c.Request().Context(), doctorID, dayStart, dayEnd)
	if err != nil {
		return err
	}

	type slotResponse struct {
		ID       uuid.UUID `json:"id"`
		DoctorID uuid.UUID `json:"doctor_id"`
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
		Status   string    `json:"status"`
	}

	result := make([]slotResponse, len(slots))
	for i, s := range slots {
		result[i] = slotResponse{
			ID:       s.ID,
			DoctorID: s.DoctorID,
			StartsAt: s.StartsAt,
			EndsAt:   s.EndsAt,
			Status:   string(s.Status),
		}
	}

	return c.JSON(http.StatusOK, map[string]any{"slots": result})
}
