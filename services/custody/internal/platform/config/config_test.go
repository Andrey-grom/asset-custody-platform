package config_test

import (
	"testing"
	"time"

	"github.com/Andrey-grom/asset-custody-platform/services/custody/internal/platform/config"
)

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://custody:custody@localhost:5432/custody?sslmode=disable")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("SHUTDOWN_TIMEOUT", "3s")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":9090" {
		t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 3*time.Second {
		t.Fatalf("ShutdownTimeout = %s", cfg.ShutdownTimeout)
	}
	if cfg.DatabaseURL == "" {
		t.Fatal("DatabaseURL is empty")
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/custody")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("ShutdownTimeout = %s", cfg.ShutdownTimeout)
	}
}

func TestLoadRejectsMissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", " ")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load() error = nil, want missing DATABASE_URL")
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/custody")

	t.Run("log level", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "verbose")
		if _, err := config.Load(); err == nil {
			t.Fatal("Load() error = nil, want invalid LOG_LEVEL")
		}
	})

	t.Run("shutdown timeout", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "info")
		t.Setenv("SHUTDOWN_TIMEOUT", "nope")
		if _, err := config.Load(); err == nil {
			t.Fatal("Load() error = nil, want invalid SHUTDOWN_TIMEOUT")
		}
	})

	t.Run("non-positive shutdown timeout", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "info")
		t.Setenv("SHUTDOWN_TIMEOUT", "0s")
		if _, err := config.Load(); err == nil {
			t.Fatal("Load() error = nil, want positive SHUTDOWN_TIMEOUT")
		}
	})
}
