package main

import (
	"net/http"

	"alimmun.com/backend/internal/httpapi"
	"alimmun.com/backend/internal/httpapi/auth"
)

func newMux(
	authHandler *auth.Handler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/healthz", httpapi.Health)

	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	return mux
}
