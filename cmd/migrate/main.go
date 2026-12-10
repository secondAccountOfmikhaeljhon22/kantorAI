// Command migrate menjalankan migrasi skema database (GORM AutoMigrate).
//
//	go run ./cmd/migrate
package main

import (
	"context"
	"log/slog"
	"os"

	"kantorAI/internal/config"
	"kantorAI/internal/infrastructure/database"
	"kantorAI/internal/migration"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	db, err := database.NewPostgres(context.Background(), cfg.DB)
	if err != nil {
		log.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := migration.Run(db); err != nil {
		log.Error("migration failed", "error", err)
		os.Exit(1)
	}
	log.Info("migration completed", "tables", len(migration.Models()))
}
