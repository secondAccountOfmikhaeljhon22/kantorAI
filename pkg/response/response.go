// Package response berisi helper format respons JSON yang seragam untuk semua endpoint.
package response

import (
	"encoding/json"
	"net/http"
)

// Body adalah format standar respons API.
type Body struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// JSON menulis respons JSON dengan status code tertentu.
func JSON(w http.ResponseWriter, code int, success bool, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(Body{Success: success, Message: message, Data: data})
}

// Error menulis respons error standar.
func Error(w http.ResponseWriter, code int, message string) {
	JSON(w, code, false, message, nil)
}
