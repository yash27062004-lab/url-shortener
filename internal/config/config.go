package config

import{
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
}

type Config struct {
	Port            string        // e.g. "8080"
	DatabaseURL     string        // postgres://user:pass@host:5432/db?sslmode=disable
	RedisURL        string        // redis://localhost:6379/0
	BaseURL         string        // https://short.ly  (used to build short_url in response)
	ReadTimeout     time.Duration // HTTP server read timeout
	WriteTimeout    time.Duration // HTTP server write timeout
	ShutdownTimeout time.Duration // graceful shutdown wait
}

var ErrMissingEnv = errors.New("missing required env var")

func Load() (*Config, error) {
	// TIP: defaults via getEnv(key, fallback). Required vars use getEnvRequired.
	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"), // required -> validated below
		RedisURL:        os.Getenv("REDIS_URL"),    // optional-ish -> validated below
		BaseURL:         getEnv("BASE_URL", "http://localhost:8080"),
		ReadTimeout:     getDurationEnv("HTTP_READ_TIMEOUT", 5*time.Second),
		WriteTimeout:    getDurationEnv("HTTP_WRITE_TIMEOUT", 10*time.Second),
		ShutdownTimeout: getDurationEnv("SHUTDOWN_TIMEOUT", 15*time.Second),
	}

	// VALIDATE — fail fast at startup, never at first request.
	// Rule: if config is wrong, panic at boot, not at 3am in prod.
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL: %w", ErrMissingEnv)
	}
	if cfg.RedisURL == "" {
		return nil, fmt.Errorf("REDIS_URL: %w", ErrMissingEnv)
	}
	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return nil, fmt.Errorf("PORT %q is not a number: %w", cfg.Port, err)
	}

	// All good — hand back pointer. Caller (main.go) owns it.
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func getDurationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}
