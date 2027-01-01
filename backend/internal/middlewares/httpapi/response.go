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
		writeInternalError(w, r, err)
		slog.Error("failed to marshal response", "error", err)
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

func writeError(w http.ResponseWriter, r *http.Request, status int, code string, message string) {
	writeJSON(w, r, status, response{Error: &apiError{Code: code, Message: message}})
}

func writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	requestId := uuid.NewV4().String()

	slog.Error(
		"handler processing error",
		"request_id", requestId,
		"path", r.URL.Path,
		"error", err,
	)

	writeJSON(
		w, r, http.StatusInternalServerError,
		response{
			Error: &apiError{Code: "internal_error", Message: "an unknown error occurred"},
			Metadata: map[string]string{
				"request_id": requestId,
				"path":       r.URL.Path,
			},
		},
	)
}
