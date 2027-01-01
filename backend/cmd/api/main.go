package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"alimmun.com/backend/internal/cache"
	"alimmun.com/backend/internal/database"
	"alimmun.com/backend/internal/httpapi/auth"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "load configuration: %v\n", err)
		if err != nil {
			fmt.Printf("failed to load configuration: %v\n", err)
		}
		os.Exit(1)
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))
	slog.Info("environment loaded", "log_level", cfg.LogLevel)

	if err := run(cfg); err != nil {
		slog.Error("run() error happened", "error", err)
		os.Exit(1)
	}
}

func run(cfg config) error {
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	pool, err := db.DB()
	if err != nil {
		return fmt.Errorf("get db pool: %w", err)
	}
	defer func(pool *sql.DB) {
		if err := pool.Close(); err != nil {
			slog.Error("failed to close PostgreSQL pool", "error", err)
		}
	}(pool)

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = pool.PingContext(pingCtx)
	cancel()
	if err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	slog.Info("PostgreSQL connection opened")

	redisClient, err := cache.OpenRedis(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("open redis client: %w", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.Error("failed to close redis client", "error", err)
		}
	}()

	redisPingCtx, cancelRedisPing := context.WithTimeout(context.Background(), 5*time.Second)
	err = redisClient.Ping(redisPingCtx).Err()
	cancelRedisPing()
	if err != nil {
		return fmt.Errorf("ping Redis: %w", err)
	}

	slog.Info("Redis connection opened")

	authRepository := auth.NewRepository(db)
	authService := auth.NewService(authRepository)
	authHandler := auth.CreateHandler(authService, cfg.AppEnv == "prod")

	server := http.Server{
		Addr: cfg.HTTPAddr,
		Handler: newMux(
			authHandler,
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErr <- err
	}()

	slog.Info("starting HTTP server", "addr", server.Addr)

	select {
	case err := <-serveErr:
		return err
	case <-signalCtx.Done():
		stop()
	}

	slog.Info("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	return <-serveErr
}
