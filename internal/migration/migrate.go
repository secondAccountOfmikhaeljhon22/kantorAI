// Package migration menjalankan migrasi skema database memakai GORM.
//
// GORM HANYA dipakai untuk migrasi (AutoMigrate). Semua query aplikasi
// ditulis manual di lapisan repository memakai database/sql.
package migration

import (
	"database/sql"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Run menjalankan AutoMigrate untuk semua model di Models(),
// memakai koneksi *sql.DB yang sudah ada (tidak membuka pool baru).
func Run(db *sql.DB) error {
	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Warn),
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		return fmt.Errorf("init gorm: %w", err)
	}

	models := Models()
	if len(models) == 0 {
		return nil
	}
	if err := gdb.AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
