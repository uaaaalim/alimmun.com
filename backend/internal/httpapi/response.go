package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"uuid"
)

type response struct {
	Data     any       `json:"data,omitempty"`
	Error    *apiError `json:"error,omitempty"`
	Metadata any       `json:"metadata,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, body response) {
	payload, err := json.Marshal(body)
	if err != nil {
		WriteInternalError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(payload)
	if err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

func writeData(w http.ResponseWriter, r *http.Request, status int, data any) {
	writeJSON(w, r, status, response{Data: data})
}

func writeMetadata(w http.ResponseWriter, r *http.Request, status int, data any, metadata any) {
	writeJSON(w, r, status, response{Data: data, Metadata: metadata})
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code string, message string) {
	writeJSON(w, r, status, response{Error: &apiError{Code: code, Message: message}})
}

func WriteInternalError(w http.ResponseWriter, r *http.Request, err error) {
	writeServerError(w, r, http.StatusInternalServerError, "internal_error", "an unknown error occurred", err)
}

func writeServerError(w http.ResponseWriter, r *http.Request, status int, code, message string, err error) {
	requestID := uuid.NewV4().String()

	slog.ErrorContext(
		r.Context(),
		"handler processing error",
		"request_id", requestID,
		"path", r.URL.Path,
		"status", status,
		"error_code", code,
		"error", err,
	)

	writeJSON(
		w, r, status,
		response{
			Error: &apiError{Code: code, Message: message},
			Metadata: map[string]string{
				"request_id": requestID,
				"path":       r.URL.Path,
			},
		},
	)
}
