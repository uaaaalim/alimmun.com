package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"alimmun.com/backend/internal/httpapi"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	ID        string `json:"id"`
	ExpiresAt string `json:"expires_at"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)

	var input loginRequest
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "invalid_body", "invalid request body")
		return
	}

	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" || input.Password == "" {
		httpapi.WriteError(w, r, http.StatusBadRequest,
			"missing_credentials", "username and password are required.")
		return
	}

	user, err := h.service.Authenticate(r.Context(), input.Username, input.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		httpapi.WriteError(w, r, http.StatusUnauthorized,
			"invalid_credentials", "invalid username or password.")
		return
	}
	if err != nil {
		httpapi.WriteDependencyError(w, r, err)
		return
	}

	ipAddress, err := httpapi.ClientIP(r)
	if err != nil {
		httpapi.WriteError(w, r, http.StatusBadRequest, "invalid_ip", "invalid ip address")
		return
	}

	session, token, err := h.service.CreateSession(
		r.Context(), user.ID, r.UserAgent(), ipAddress,
	)
	if err != nil {
		httpapi.WriteDependencyError(w, r, err)
		return
	}

	response := loginResponse{
		ID:        session.ID,
		ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/api/v1",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	httpapi.WriteData(w, r, http.StatusOK, response)
}
