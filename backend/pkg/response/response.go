package response

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"rolldex/backend/pkg/apperr"
)

type envelope struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// OK writes a 200 JSON response.
func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, envelope{Data: data})
}

// Created writes a 201 JSON response.
func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, envelope{Data: data})
}

// Error writes an error JSON response.
// Automatically maps domain errors to HTTP status codes via apperr.
func Error(w http.ResponseWriter, err error) {
	status := apperr.HTTPStatus(err)

	// Don't leak internal error details on 5xx
	message := err.Error()
	if status == http.StatusInternalServerError {
		slog.Error("internal server error", "err", err)
		message = "internal server error"
	}

	write(w, status, envelope{Error: message})
}

// NoContent writes a 204 response with no body.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func write(w http.ResponseWriter, status int, body envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to encode response", "err", err)
	}
}
