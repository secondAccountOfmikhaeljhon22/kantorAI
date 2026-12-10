// Package repository berisi implementasi akses data dan dependency eksternal.
package repository

import (
	"context"
	"time"

	"kantorAI/internal/domain"
)

// Pinger adalah dependency apa pun yang bisa dicek hidup/matinya,
// misalnya *sql.DB (punya PingContext), Redis client, atau API eksternal.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// healthRepository mengecek semua dependency yang didaftarkan.
type healthRepository struct {
	checks map[string]Pinger
}

// NewHealthRepository membuat repository kesehatan.
// checks: nama komponen -> dependency yang akan di-ping.
// Contoh nanti: NewHealthRepository(map[string]Pinger{"database": db})
func NewHealthRepository(checks map[string]Pinger) domain.HealthRepository {
	if checks == nil {
		checks = map[string]Pinger{}
	}
	return &healthRepository{checks: checks}
}

func (r *healthRepository) CheckComponents(ctx context.Context) []domain.ComponentHealth {
	results := make([]domain.ComponentHealth, 0, len(r.checks))
	for name, p := range r.checks {
		start := time.Now()
		c := domain.ComponentHealth{Name: name, Status: domain.StatusUp}
		if err := p.PingContext(ctx); err != nil {
			c.Status = domain.StatusDown
			c.Error = err.Error()
		}
		c.Latency = time.Since(start)
		results = append(results, c)
	}
	return results
}
