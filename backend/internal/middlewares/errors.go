package middlewares

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"

	"alimmun.com/backend/internal/database"
	"alimmun.com/backend/internal/httpapi"
)

type HandlerFunc func(http.ResponseWriter, *http.Request) error

func HandleErrors(next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)
		var responseError *httpapi.Error
		switch {
		case err == nil, errors.Is(r.Context().Err(), context.Canceled):
			return
		case errors.As(err, &responseError):
			httpapi.WriteError(w, r, responseError.Status, responseError.Code, responseError.Message)
		case dependencyUnavailable(err):
			slog.ErrorContext(r.Context(), "dependency unavailable", "path", r.URL.Path, "error", err)
			httpapi.WriteError(
				w, r, http.StatusServiceUnavailable,
				"service_unavailable", "Service temporarily unavailable.",
			)
		default:
			httpapi.WriteInternalError(w, r, err)
		}
	}
}

func dependencyUnavailable(err error) bool {
	var networkError *net.OpError
	var connectError *pgconn.ConnectError
	if errors.Is(err, database.ErrUnavailable) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, redis.ErrPoolTimeout) ||
		redis.IsLoadingError(err) ||
		errors.As(err, &networkError) ||
		errors.As(err, &connectError) {
		return true
	}

	if postgresError, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch postgresError.Code {
		case "57P01", "57P02", "57P03":
			return true
		}
	}
	return false
}
