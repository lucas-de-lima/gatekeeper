package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/config"
)

const testJWTSecret = "0123456789abcdef0123456789abcdef"

func TestLoad_Defaults(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/gatekeeper?sslmode=disable")
	t.Setenv("JWT_SECRET", testJWTSecret)
	t.Setenv("JWT_TTL", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_PORT", "")
	t.Setenv("LOG_LEVEL", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.AppEnv != "development" {
		t.Errorf("expected AppEnv=development, got %q", cfg.AppEnv)
	}
	if cfg.HTTPPort != 8080 {
		t.Errorf("expected HTTPPort=8080, got %d", cfg.HTTPPort)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected LogLevel=info, got %q", cfg.LogLevel)
	}
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/gatekeeper?sslmode=disable" {
		t.Errorf("unexpected DatabaseURL: %q", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != testJWTSecret {
		t.Errorf("unexpected JWTSecret: %q", cfg.JWTSecret)
	}
	if cfg.JWTTTL != 24*time.Hour {
		t.Errorf("expected JWTTTL=24h, got %v", cfg.JWTTTL)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "")
	if err := os.Unsetenv("DATABASE_URL"); err != nil {
		t.Fatalf("unsetenv failed: %v", err)
	}

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when DATABASE_URL is missing, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("expected error to mention DATABASE_URL, got %q", err.Error())
	}
}

func TestLoad_InvalidHTTPPort(t *testing.T) {
	cases := []struct {
		name string
		port string
	}{
		{"non-numeric", "abc"},
		{"zero", "0"},
		{"negative", "-1"},
		{"too high", "65536"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/gatekeeper")
			t.Setenv("JWT_SECRET", testJWTSecret)
			t.Setenv("HTTP_PORT", tc.port)

			_, err := config.Load()
			if err == nil {
				t.Fatalf("expected error for HTTP_PORT=%q, got nil", tc.port)
			}
			if !strings.Contains(err.Error(), "HTTP_PORT") {
				t.Errorf("expected error to mention HTTP_PORT, got %q", err.Error())
			}
		})
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/gatekeeper")
	t.Setenv("JWT_SECRET", testJWTSecret)
	t.Setenv("LOG_LEVEL", "verbose")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid LOG_LEVEL, got nil")
	}
	if !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Errorf("expected error to mention LOG_LEVEL, got %q", err.Error())
	}
}

func TestLoad_ValidLogLevelsCaseInsensitive(t *testing.T) {
	for _, level := range []string{"DEBUG", "Info", "WARN", "error"} {
		t.Run(level, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/gatekeeper")
			t.Setenv("JWT_SECRET", testJWTSecret)
			t.Setenv("LOG_LEVEL", level)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("expected no error for LOG_LEVEL=%q, got %v", level, err)
			}
			if cfg.LogLevel != strings.ToLower(level) {
				t.Errorf("expected normalized LogLevel=%q, got %q", strings.ToLower(level), cfg.LogLevel)
			}
		})
	}
}

func TestLoad_DotEnvAndOSPrecedence(t *testing.T) {
	dir := t.TempDir()
	envContent := "APP_ENV=staging\nHTTP_PORT=9090\nLOG_LEVEL=debug\nDATABASE_URL=postgres://dotenv:secret@localhost/db\nJWT_SECRET=" + testJWTSecret + "\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(envContent), 0o600); err != nil {
		t.Fatalf("write .env failed: %v", err)
	}
	t.Chdir(dir)

	// Clear env vars that might leak, override only HTTP_PORT via OS env.
	for _, k := range []string{"APP_ENV", "LOG_LEVEL", "DATABASE_URL", "JWT_SECRET", "JWT_TTL"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unsetenv %s failed: %v", k, err)
		}
	}
	t.Setenv("HTTP_PORT", "7070")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.AppEnv != "staging" {
		t.Errorf("expected AppEnv=staging from .env, got %q", cfg.AppEnv)
	}
	if cfg.HTTPPort != 7070 {
		t.Errorf("expected OS env HTTP_PORT=7070 to take precedence, got %d", cfg.HTTPPort)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("expected LogLevel=debug from .env, got %q", cfg.LogLevel)
	}
	if cfg.DatabaseURL != "postgres://dotenv:secret@localhost/db" {
		t.Errorf("unexpected DatabaseURL from .env: %q", cfg.DatabaseURL)
	}
}
