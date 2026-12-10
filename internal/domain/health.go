// Package domain berisi entity dan kontrak (interface) inti aplikasi.
// Lapisan ini tidak boleh bergantung pada lapisan lain (repository, service, delivery).
package domain

import (
	"context"
	"time"
)

// Status kesehatan sebuah komponen atau aplikasi.
type Status string

const (
	StatusUp   Status = "up"
	StatusDown Status = "down"
)

// ComponentHealth adalah hasil pengecekan satu dependency (database, cache, dll).
type ComponentHealth struct {
	Name    string        `json:"name"`
	Status  Status        `json:"status"`
	Latency time.Duration `json:"-"`
	Error   string        `json:"error,omitempty"`
}

// Health adalah entity kesehatan aplikasi secara keseluruhan.
type Health struct {
	Status     Status            `json:"status"`
	App        string            `json:"app"`
	Version    string            `json:"version"`
	Uptime     string            `json:"uptime"`
	Timestamp  time.Time         `json:"timestamp"`
	Components []ComponentHealth `json:"components"`
}

// HealthRepository adalah kontrak akses data/dependency untuk pengecekan kesehatan.
// Implementasinya ada di lapisan repository.
type HealthRepository interface {
	CheckComponents(ctx context.Context) []ComponentHealth
}

// HealthService adalah kontrak logika bisnis (use case) untuk kesehatan aplikasi.
// Implementasinya ada di lapisan service.
type HealthService interface {
	Check(ctx context.Context) Health
}
