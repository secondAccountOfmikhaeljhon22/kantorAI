package service

import (
	"context"
	"testing"
	"time"

	"kantorAI/internal/domain"
)

type fakeRepo struct{ comps []domain.ComponentHealth }

func (f fakeRepo) CheckComponents(context.Context) []domain.ComponentHealth { return f.comps }

func TestHealthService_Check(t *testing.T) {
	tests := []struct {
		name  string
		comps []domain.ComponentHealth
		want  domain.Status
	}{
		{"no components", nil, domain.StatusUp},
		{"all up", []domain.ComponentHealth{{Name: "db", Status: domain.StatusUp}}, domain.StatusUp},
		{"one down", []domain.ComponentHealth{
			{Name: "db", Status: domain.StatusUp},
			{Name: "cache", Status: domain.StatusDown},
		}, domain.StatusDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewHealthService(fakeRepo{tt.comps}, "kantorAI", "test", time.Second)
			got := svc.Check(context.Background())
			if got.Status != tt.want {
				t.Fatalf("status = %s, want %s", got.Status, tt.want)
			}
			if got.App != "kantorAI" || got.Version != "test" {
				t.Fatalf("unexpected app/version: %+v", got)
			}
		})
	}
}
