package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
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

func writeJSON(w http.ResponseWriter, status int, body response) {
	payload, err := json.Marshal(body)
	if err != nil {
		writeInternalError(w, err)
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

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, response{Data: data})
}

func writeMetadata(w http.ResponseWriter, status int, data any, metadata any) {
	writeJSON(w, status, response{Data: data, Metadata: metadata})
}

func writeInternalError(w http.ResponseWriter, err error) {

}
