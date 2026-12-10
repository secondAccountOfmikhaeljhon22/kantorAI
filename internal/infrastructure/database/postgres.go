// Package database mengelola koneksi PostgreSQL.
// Koneksi utama memakai database/sql + driver pgx, sehingga repository
// menulis query SQL sendiri (query based). GORM tidak dipakai di sini.
package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // registrasi driver "pgx" untuk database/sql

	"kantorAI/internal/config"
)

// NewPostgres membuka pool koneksi PostgreSQL, mengatur pool, lalu memastikan DB bisa di-ping.
func NewPostgres(ctx context.Context, cfg config.DBConfig) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres %s:%s/%s: %w", cfg.Host, cfg.Port, cfg.Name, err)
	}
	return db, nil
}
