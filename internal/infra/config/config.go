package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultAppEnv      = "development"
	defaultHTTPPort    = 8080
	defaultLogLevel    = "info"
	defaultJWTTTL      = 24 * time.Hour
	minJWTSecretLength = 32
)

// Config holds the application runtime configuration loaded from environment variables.
type Config struct {
	AppEnv      string
	HTTPPort    int
	LogLevel    string
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration
}

// Load reads an optional .env file (ignoring missing files) and parses environment variables.
// OS environment variables always take precedence over values in .env.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config: failed to load .env file: %w", err)
	}

	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = defaultAppEnv
	}

	httpPort := defaultHTTPPort
	if rawPort := strings.TrimSpace(os.Getenv("HTTP_PORT")); rawPort != "" {
		port, err := strconv.Atoi(rawPort)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("config: invalid HTTP_PORT: must be an integer between 1 and 65535")
		}
		httpPort = port
	}

	logLevel := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if logLevel == "" {
		logLevel = defaultLogLevel
	}
	switch logLevel {
	case "debug", "info", "warn", "error":
	default:
		return nil, fmt.Errorf("config: invalid LOG_LEVEL: must be one of debug, info, warn, error")
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return nil, fmt.Errorf("config: missing required environment variable DATABASE_URL")
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len([]byte(jwtSecret)) < minJWTSecretLength {
		return nil, fmt.Errorf("config: invalid JWT_SECRET: must be set and at least %d bytes", minJWTSecretLength)
	}

	jwtTTL := defaultJWTTTL
	if rawTTL := strings.TrimSpace(os.Getenv("JWT_TTL")); rawTTL != "" {
		d, err := time.ParseDuration(rawTTL)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("config: invalid JWT_TTL: must be a positive duration")
		}
		jwtTTL = d
	}

	return &Config{
		AppEnv:      appEnv,
		HTTPPort:    httpPort,
		LogLevel:    logLevel,
		DatabaseURL: databaseURL,
		JWTSecret:   jwtSecret,
		JWTTTL:      jwtTTL,
	}, nil
}
