package main

import (
	"fmt"
	"log/slog"
	"os"
)

type config struct {
	AppEnv      string
	HTTPAddr    string
	LogLevel    slog.Level
	DatabaseURL string
	RedisURL    string
}

func loadConfig() (config, error) {
	cfg := config{
		AppEnv:      getEnv("APP_ENV", "prod"),
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		RedisURL:    getEnv("REDIS_URL", ""),
	}

	if cfg.AppEnv != "dev" && cfg.AppEnv != "prod" {
		return config{}, fmt.Errorf("APP_ENV must be dev or prod")
	}
	if cfg.HTTPAddr == "" {
		return config{}, fmt.Errorf("HTTP_ADDR must not be empty")
	}
	if cfg.DatabaseURL == "" {
		return config{}, fmt.Errorf("DATABASE_URL must not be empty")
	}
	if cfg.RedisURL == "" {
		return config{}, fmt.Errorf("REDIS_URL must not be empty")
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "INFO"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
