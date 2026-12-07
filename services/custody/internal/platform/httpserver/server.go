// Package httpserver is the custody HTTP API.
package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const readinessTimeout = 2 * time.Second

// ReadinessChecker reports whether a dependency required to serve traffic is up.
type ReadinessChecker interface {
	Ping(ctx context.Context) error
}

type statusResponse struct {
	Status string `json:"status"`
}

// New routes the liveness and readiness endpoints.
//
// GET /healthz reports that the process is up.
// GET /readyz pings the checker and returns 503 when it fails.
// Checker errors are logged and are not included in the response body.
func New(checker ReadinessChecker, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(logger, w, http.StatusOK, statusResponse{Status: "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if checker == nil {
			logger.Error("readiness checker is not configured")
			writeJSON(logger, w, http.StatusServiceUnavailable, statusResponse{Status: "not_ready"})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
		defer cancel()

		if err := checker.Ping(ctx); err != nil {
			logger.ErrorContext(ctx, "readiness check failed", "err", err)
			writeJSON(logger, w, http.StatusServiceUnavailable, statusResponse{Status: "not_ready"})
			return
		}
		writeJSON(logger, w, http.StatusOK, statusResponse{Status: "ok"})
	})
	return mux
}

func writeJSON(logger *slog.Logger, w http.ResponseWriter, status int, body statusResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Error("write json response", "err", err)
	}
}
