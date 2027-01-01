package httpapi

import "net/http"

func Health(w http.ResponseWriter, r *http.Request) error {
	writeData(w, r, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
