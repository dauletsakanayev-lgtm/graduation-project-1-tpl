package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
)

// Login обрабатывает POST /api/user/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Login == "" || req.Password == "" {
		http.Error(w, "login and password required", http.StatusBadRequest)
		return
	}

	token, err := h.svc.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidCredentials):
			http.Error(w, "invalid login or password", http.StatusUnauthorized)
		default:
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}
	setAuthToken(w, token)
	w.WriteHeader(http.StatusOK)
}
