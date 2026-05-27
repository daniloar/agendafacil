package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/agendafacil/agendafacil/internal/domain"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const requestIDKey = "request_id"

func RequestIDMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := uuid.New().String()
		c.Set(requestIDKey, id)
		c.Response().Header().Set("X-Request-ID", id)
		return next(c)
	}
}

func LogMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()
		err := next(c)
		slog.Info("request",
			"request_id", c.Get(requestIDKey),
			"method", c.Request().Method,
			"path", c.Request().URL.Path,
			"status", c.Response().Status,
			"latency", time.Since(start).String(),
		)
		return err
	}
}

func ErrorHandlerMiddleware(err error, c echo.Context) {
	reqID, _ := c.Get(requestIDKey).(string)
	c.Response().Header().Set("X-Request-ID", reqID)

	code := http.StatusInternalServerError
	body := map[string]string{"error": "internal_error", "message": "Erro interno."}

	switch {
	case errors.Is(err, domain.ErrSlotUnavailable):
		code = http.StatusConflict
		body = map[string]string{"error": "slot_unavailable", "message": "O slot selecionado não está disponível."}
	case errors.Is(err, domain.ErrSlotNotFound):
		code = http.StatusNotFound
		body = map[string]string{"error": "slot_not_found", "message": "Slot não encontrado."}
	case errors.Is(err, domain.ErrReservationExpired):
		code = http.StatusGone
		body = map[string]string{"error": "reservation_expired", "message": "O prazo de confirmação expirou. Tente novamente."}
	default:
		var he *echo.HTTPError
		if errors.As(err, &he) {
			code = he.Code
		}
		slog.Error("unhandled error", "error", err, "request_id", reqID)
	}

	if !c.Response().Committed {
		_ = c.JSON(code, body)
	}
}
