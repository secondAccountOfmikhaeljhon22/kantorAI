// Package handler berisi controller REST API (lapisan delivery).
// Handler hanya menerjemahkan HTTP <-> service, tanpa logika bisnis.
package handler

import (
	"net/http"

	"kantorAI/internal/domain"
	"kantorAI/pkg/response"
)

// HealthHandler adalah controller untuk endpoint kesehatan.
type HealthHandler struct {
	service domain.HealthService
}

// NewHealthHandler membuat HealthHandler.
func NewHealthHandler(s domain.HealthService) *HealthHandler {
	return &HealthHandler{service: s}
}

// Check menangani GET /api/v1/health.
// 200 jika semua komponen up, 503 jika ada yang down.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	health := h.service.Check(r.Context())

	if health.Status == domain.StatusDown {
		response.JSON(w, http.StatusServiceUnavailable, false, "service unhealthy", health)
		return
	}
	response.JSON(w, http.StatusOK, true, "service healthy", health)
}
