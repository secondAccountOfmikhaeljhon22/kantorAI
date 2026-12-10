// Entry point REST API kantorAI.
// File ini adalah "composition root": tempat semua lapisan dirakit (dependency injection manual).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kantorAI/internal/config"
	"kantorAI/internal/delivery/http/handler"
	"kantorAI/internal/delivery/http/router"
	"kantorAI/internal/repository"
	"kantorAI/internal/service"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Repository: daftarkan dependency yang ingin dicek di sini, mis. {"database": db}
	healthRepo := repository.NewHealthRepository(map[string]repository.Pinger{})

	// Service
	healthSvc := service.NewHealthService(healthRepo, cfg.AppName, cfg.AppVersion, cfg.HealthCheckTimeout)

	// Handler (controller)
	healthHandler := handler.NewHealthHandler(healthSvc)

	// Router
	r := router.New(router.Handlers{Health: healthHandler}, log)

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Info("server started", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("forced shutdown", "error", err)
	}
	log.Info("server stopped")
}
