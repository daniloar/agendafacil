package handler

import (
	"net/http"

	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ConfirmHandler struct {
	uc *usecase.ConfirmReservation
}

func NewConfirmHandler(uc *usecase.ConfirmReservation) *ConfirmHandler {
	return &ConfirmHandler{uc: uc}
}

func (h *ConfirmHandler) Handle(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, map[string]string{
			"error":   "reservation_not_found",
			"message": "Reserva não encontrada.",
		})
	}

	appointment, err := h.uc.Execute(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, map[string]any{
		"appointment_id": appointment.ID,
		"slot_id":        appointment.SlotID,
		"patient_id":     appointment.PatientID,
		"doctor_id":      appointment.DoctorID,
		"confirmed_at":   appointment.ConfirmedAt,
		"status":         "confirmed",
	})
}
