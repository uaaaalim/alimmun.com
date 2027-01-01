package main

import (
	"fmt"
	"log/slog"
	"os"
)

type config struct {
	HTTPAddr string
	LogLevel slog.Level
}

func loadConfig() (config, error) {
	cfg := config{
		HTTPAddr: getEnv("HTTP_ADDR", ":8080"),
	}
	if cfg.HTTPAddr == "" {
		return config{}, fmt.Errorf("HTTP_ADDR must not be empty")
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
