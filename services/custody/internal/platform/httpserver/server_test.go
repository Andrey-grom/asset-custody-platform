package httpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Andrey-grom/asset-custody-platform/services/custody/internal/platform/httpserver"
)

type checkerFunc func(context.Context) error

func (f checkerFunc) Ping(ctx context.Context) error {
	return f(ctx)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHealthz(t *testing.T) {
	handler := httpserver.New(checkerFunc(func(context.Context) error { return nil }), discardLogger())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := decodeStatus(t, rec); got != "ok" {
		t.Fatalf("status body = %q", got)
	}
}

func TestHealthzRejectsOtherMethods(t *testing.T) {
	handler := httpserver.New(checkerFunc(func(context.Context) error { return nil }), discardLogger())

	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestReadyz(t *testing.T) {
	t.Run("ready", func(t *testing.T) {
		handler := httpserver.New(checkerFunc(func(context.Context) error { return nil }), discardLogger())
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := decodeStatus(t, rec); got != "ok" {
			t.Fatalf("status body = %q", got)
		}
	})

	t.Run("not ready", func(t *testing.T) {
		const secret = "password-in-driver-error"
		handler := httpserver.New(checkerFunc(func(context.Context) error {
			return errors.New(secret)
		}), discardLogger())
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		raw := rec.Body.String()
		if strings.Contains(raw, secret) {
			t.Fatal("response leaked the checker error")
		}
		if got := decodeStatus(t, rec); got != "not_ready" {
			t.Fatalf("status body = %q", got)
		}
	})

	t.Run("missing checker", func(t *testing.T) {
		handler := httpserver.New(nil, discardLogger())
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}

func decodeStatus(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body.Status
}
