// Package service berisi logika bisnis (use case) aplikasi.
package service

import (
	"context"
	"sort"
	"time"

	"kantorAI/internal/domain"
)

type healthService struct {
	repo      domain.HealthRepository
	appName   string
	version   string
	startedAt time.Time
	timeout   time.Duration
}

// NewHealthService membuat service kesehatan.
func NewHealthService(repo domain.HealthRepository, appName, version string, timeout time.Duration) domain.HealthService {
	return &healthService{
		repo:      repo,
		appName:   appName,
		version:   version,
		startedAt: time.Now(),
		timeout:   timeout,
	}
}

// Check menjalankan pengecekan semua komponen dan menentukan status keseluruhan:
// jika satu saja komponen "down", maka aplikasi dianggap "down".
func (s *healthService) Check(ctx context.Context) domain.Health {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	components := s.repo.CheckComponents(ctx)
	sort.Slice(components, func(i, j int) bool { return components[i].Name < components[j].Name })

	status := domain.StatusUp
	for _, c := range components {
		if c.Status == domain.StatusDown {
			status = domain.StatusDown
			break
		}
	}

	return domain.Health{
		Status:     status,
		App:        s.appName,
		Version:    s.version,
		Uptime:     time.Since(s.startedAt).Round(time.Second).String(),
		Timestamp:  time.Now().UTC(),
		Components: components,
	}
}
