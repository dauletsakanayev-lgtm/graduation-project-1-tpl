package accrual

import (
	"context"
	"errors"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage"
	"github.com/rs/zerolog/log"
)

// Worker периодически опрашивает accrual систему о заказах в обработке
type Worker struct {
	client   *Client
	repo     storage.Repository
	interval time.Duration
}

// NewWorker создаёт нового воркера
func NewWorker(client *Client, repo storage.Repository) *Worker {
	return &Worker{
		client:   client,
		repo:     repo,
		interval: 2 * time.Second,
	}
}

// Run запускает фоновый цикл опроса
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processOrder(ctx)
		}
	}
}

// processOrders получает заказы NEW/PROCESSING и опрашивает accrual
func (w *Worker) processOrder(ctx context.Context) {
	orders, err := w.repo.GetPendingOrders(ctx)
	if err != nil {
		log.Error().Err(err).Msg("get pending orders")
		return
	}

	for _, order := range orders {
		if ctx.Err() != nil {
			return
		}

		ar, err := w.client.GetOrderAccrual(order.Number)
		if err != nil {
			//429 - пауза на Retry-After
			var tooMany *ErrTooManyRequests
			if errors.As(err, &tooMany) {
				log.Warn().Dur("wait", tooMany.RetryAfter).Msg("accrual rate limit")
				select {
				case <-ctx.Done():
					return
				case <-time.After(tooMany.RetryAfter):
				}
				return
			}
			if errors.Is(err, ErrNotFound) {
				continue //заказ ещё не дошёл до accrual
			}
			log.Error().Err(err).Str("order", order.Number).Msg("accrual request")
			continue
		}

		// маппинг статусов: REGISTERED → PROCESSING, остальные совпадают
		status := mapStatus(ar.Status)

		// обновляем только если статус изменился
		if status != order.Status {
			if err := w.repo.UpdateOrderStatus(ctx, order.Number, status, ar.Accrual); err != nil {
				log.Error().Err(err).Str("order", order.Number).Msg("update order")
			}
		}
	}
}

// mapStatus конвертирует статус accrual в наш OrderStatus
func mapStatus(s string) models.OrderStatus {
	switch s {
	case "REGISTERED":
		return models.StatusProcessing
	case "PROCESSING":
		return models.StatusProcessing
	case "INVALID":
		return models.StatusInvalid
	case "PROCESSED":
		return models.StatusProcessed
	default:
		return models.StatusNew
	}
}
