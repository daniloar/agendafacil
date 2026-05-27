package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/agendafacil/agendafacil/internal/handler"
	db "github.com/agendafacil/agendafacil/internal/infra/db"
	"github.com/agendafacil/agendafacil/internal/infra"
	"github.com/agendafacil/agendafacil/internal/repository/postgres"
	"github.com/agendafacil/agendafacil/internal/usecase"
	"github.com/labstack/echo/v4"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := infra.LoadConfig()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	pool, err := db.NewPool(cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	slotRepo := postgres.NewSlotRepository(pool)
	reservationRepo := postgres.NewReservationRepository(pool)
	waitlistRepo := postgres.NewWaitlistRepository(pool)

	reserveUC := usecase.NewReserveSlot(slotRepo)
	confirmUC := usecase.NewConfirmReservation(slotRepo, reservationRepo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go usecase.StartExpirationJob(ctx, slotRepo, waitlistRepo, cfg.ExpirationInterval)

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandlerMiddleware
	e.Use(handler.RequestIDMiddleware)
	e.Use(handler.LogMiddleware)

	v1 := e.Group("/api/v1")
	v1.POST("/reservations", handler.NewReserveHandler(reserveUC).Handle)
	v1.POST("/reservations/:id/confirm", handler.NewConfirmHandler(confirmUC).Handle)
	v1.GET("/slots", handler.NewSlotsHandler(slotRepo).Handle)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		cancel()
		_ = e.Shutdown(ctx)
	}()

	slog.Info("starting server", "port", cfg.ServerPort)
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		slog.Info("server stopped", "reason", err)
	}
}
