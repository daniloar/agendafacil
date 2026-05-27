package handler

import (
	"net/http"

	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ReserveHandler struct {
	uc *usecase.ReserveSlot
}

func NewReserveHandler(uc *usecase.ReserveSlot) *ReserveHandler {
	return &ReserveHandler{uc: uc}
}

type reserveRequest struct {
	SlotID    string `json:"slot_id"`
	PatientID string `json:"patient_id"`
}

func (h *ReserveHandler) Handle(c echo.Context) error {
	var req reserveRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation_error",
			"fields": []string{"slot_id", "patient_id"},
		})
	}

	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation_error",
			"fields": []string{"slot_id"},
		})
	}
	patientID, err := uuid.Parse(req.PatientID)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, map[string]any{
			"error":  "validation_error",
			"fields": []string{"patient_id"},
		})
	}

	slot, err := h.uc.Execute(c.Request().Context(), patientID, slotID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]any{
		"reservation_id": slot.ID,
		"slot_id":        slot.ID,
		"patient_id":     slot.PatientID,
		"reserved_until": slot.ReservedUntil,
		"status":         slot.Status,
	})
}
