package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/middleware"
)

// GetBalance обрабатывает GET /api/user/balance
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	UserID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	balance, err := h.svc.GetBalance(r.Context(), UserID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(balance)
}
