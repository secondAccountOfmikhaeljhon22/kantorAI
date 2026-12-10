package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kantorAI/internal/delivery/http/handler"
	"kantorAI/internal/delivery/http/router"
	"kantorAI/internal/repository"
	"kantorAI/internal/service"
)

type pingerFunc func(context.Context) error

func (f pingerFunc) PingContext(ctx context.Context) error { return f(ctx) }

// Test integrasi: router -> handler -> service -> repository.
func newServer(checks map[string]repository.Pinger) http.Handler {
	repo := repository.NewHealthRepository(checks)
	svc := service.NewHealthService(repo, "kantorAI", "test", time.Second)
	h := handler.NewHealthHandler(svc)
	return router.New(router.Handlers{Health: h}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHealthEndpoint(t *testing.T) {
	ok := pingerFunc(func(context.Context) error { return nil })
	fail := pingerFunc(func(context.Context) error { return errors.New("connection refused") })

	tests := []struct {
		name     string
		checks   map[string]repository.Pinger
		wantCode int
		wantOK   bool
	}{
		{"healthy", map[string]repository.Pinger{"database": ok}, http.StatusOK, true},
		{"unhealthy", map[string]repository.Pinger{"database": ok, "cache": fail}, http.StatusServiceUnavailable, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newServer(tt.checks).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

			if rec.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d", rec.Code, tt.wantCode)
			}
			var body struct {
				Success bool `json:"success"`
				Data    struct {
					Status     string `json:"status"`
					Components []struct {
						Name   string `json:"name"`
						Status string `json:"status"`
					} `json:"components"`
				} `json:"data"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Success != tt.wantOK || len(body.Data.Components) != len(tt.checks) {
				t.Fatalf("unexpected body: %+v", body)
			}
		})
	}
}

func TestNotFoundAndMethod(t *testing.T) {
	srv := newServer(nil)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/health", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code = %d, want 405", rec.Code)
	}
}
