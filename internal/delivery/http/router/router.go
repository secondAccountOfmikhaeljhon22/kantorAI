// Package router mendaftarkan semua route REST API.
package router

import (
	"log/slog"
	"net/http"

	"kantorAI/internal/delivery/http/handler"
	"kantorAI/internal/delivery/http/middleware"
	"kantorAI/pkg/response"
)

// Handlers mengumpulkan semua controller. Tambahkan controller baru di sini.
type Handlers struct {
	Health *handler.HealthHandler
}

// New membuat http.Handler berisi semua route + middleware global.
func New(h Handlers, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	// v1
	mux.HandleFunc("GET /api/v1/health", h.Health.Check)

	return middleware.Chain(jsonErrors(mux),
		middleware.Recoverer(log),
		middleware.Logger(log),
	)
}

// jsonErrors mengubah respons 404/405 bawaan ServeMux (teks biasa) menjadi JSON seragam,
// tanpa menghilangkan perilaku 405 Method Not Allowed + header Allow.
func jsonErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			mux.ServeHTTP(&errorRewriter{ResponseWriter: w}, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

type errorRewriter struct {
	http.ResponseWriter
	rewritten bool
}

func (e *errorRewriter) WriteHeader(code int) {
	switch code {
	case http.StatusNotFound:
		e.rewritten = true
		response.Error(e.ResponseWriter, code, "route not found")
	case http.StatusMethodNotAllowed:
		e.rewritten = true
		response.Error(e.ResponseWriter, code, "method not allowed")
	default:
		e.ResponseWriter.WriteHeader(code)
	}
}

func (e *errorRewriter) Write(b []byte) (int, error) {
	if e.rewritten {
		return len(b), nil // buang body teks bawaan
	}
	return e.ResponseWriter.Write(b)
}
