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
	"kantorAI/internal/infrastructure/database"
	"kantorAI/internal/migration"
	"kantorAI/internal/repository"
	"kantorAI/internal/service"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Database (PostgreSQL via database/sql + pgx)
	db, err := database.NewPostgres(context.Background(), cfg.DB)
	if err != nil {
		log.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	log.Info("database connected", "host", cfg.DB.Host, "db", cfg.DB.Name)

	// Migrasi otomatis (opsional, DB_AUTO_MIGRATE=true). Di production lebih baik pakai cmd/migrate.
	if cfg.DB.AutoMigrate {
		if err := migration.Run(db); err != nil {
			log.Error("auto migrate", "error", err)
			os.Exit(1)
		}
		log.Info("auto migrate completed")
	}

	// Repository: semua dependency yang dicek oleh endpoint health
	healthRepo := repository.NewHealthRepository(map[string]repository.Pinger{
		"database": db,
	})
	// txManager := repository.NewTxManager(db) // dipakai service yang butuh transaksi (domain.Transactor)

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

	serverErr := make(chan error, 1)
	go func() {
		log.Info("server started", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-quit:
		log.Info("shutting down server")
	case err := <-serverErr:
		log.Error("server error", "error", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("forced shutdown", "error", err)
	}
	log.Info("server stopped")
}
