package main

import (
	"net/http"

	"alimmun.com/backend/internal/httpapi"
	"alimmun.com/backend/internal/middlewares"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", middlewares.HandleErrors(httpapi.Health))

	return mux
}
