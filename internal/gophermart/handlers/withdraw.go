package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/middleware"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/rs/zerolog/log"
)

type withdrawRequest struct {
	Order string  `json:"order"`
	Sum   float64 `json:"sum"`
}

// Withdraw обрабатывает POST /api/user/balance/withdraw
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req withdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	err := h.svc.Withdraw(r.Context(), userID, req.Order, req.Sum)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusOK)
	case errors.Is(err, models.ErrInvalidOrderNumber):
		http.Error(w, "invalid order number", http.StatusUnprocessableEntity) //422
	case errors.Is(err, models.ErrInsufficientBalance):
		http.Error(w, "insufficient balance", http.StatusPaymentRequired) //402
	default:
		log.Error().Err(err).Msg("withdraw failed")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}
