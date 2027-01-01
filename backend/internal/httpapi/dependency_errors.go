package httpapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"
)

func WriteDependencyError(w http.ResponseWriter, r *http.Request, err error) {
	if dependencyUnavailable(err) {
		WriteServerError(w, r, http.StatusServiceUnavailable,
			"service_unavailable", "Service temporarily unavailable.", err)
		return
	}
	WriteInternalError(w, r, err)
}

func dependencyUnavailable(err error) bool {
	var networkError *net.OpError
	var connectError *pgconn.ConnectError
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, redis.ErrPoolTimeout) ||
		redis.IsLoadingError(err) ||
		errors.As(err, &networkError) ||
		errors.As(err, &connectError) {
		return true
	}

	if postgresError, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch postgresError.Code {
		case "08001", "08003", "08006", "57P01", "57P02", "57P03", "53300":
			return true
		}
	}
	return false
}
