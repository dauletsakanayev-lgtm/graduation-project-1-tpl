package handlers

import "github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/service"

// Handler содержит зависимости для HTTP-хендлеров
type Handler struct {
	svc service.Service
}

// New создаёт новый Handler
func New(svc service.Service) *Handler {
	return &Handler{svc: svc}
}
