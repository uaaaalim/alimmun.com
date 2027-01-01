package httpapi

import "net/http"

func Health(w http.ResponseWriter, r *http.Request) {
	WriteData(w, r, http.StatusOK, map[string]string{"status": "ok"})
}
