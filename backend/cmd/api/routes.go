package main

import (
	"net/http"

	"alimmun.com/backend/internal/middlewares/httpapi"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", httpapi.Health)

	return mux
}
