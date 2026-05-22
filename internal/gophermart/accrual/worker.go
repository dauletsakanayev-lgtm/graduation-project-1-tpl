package accrual

import (
	"context"
	"errors"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/errgroup"
)

// Option настраивает воркер
type Option func(*Worker)

// WithInterval задаёт интервал опроса accrual системы
func WithInterval(d time.Duration) Option {
	return func(w *Worker) {
		w.interval = d
	}
}

// Worker периодически опрашивает accrual систему о заказах в обработке
type Worker struct {
	client   *Client
	repo     storage.Repository
	interval time.Duration
}

// NewWorker создаёт нового воркера
func NewWorker(client *Client, repo storage.Repository, opts ...Option) *Worker {
	w := &Worker{
		client:   client,
		repo:     repo,
		interval: 2 * time.Second,
	}

	for _, opt := range opts {
		opt(w)
	}
	return w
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

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(5)

	for _, order := range orders {
		g.Go(func() error {
			// если уже отменён (например, другая горутина словила 429) — выходим
			if gCtx.Err() != nil {
				return gCtx.Err()
			}

			ar, err := w.client.GetOrderAccrual(order.Number)
			if err != nil {
				//429 - пауза на Retry-After
				var tooMany *ErrTooManyRequests
				if errors.As(err, &tooMany) {
					log.Warn().Dur("wait", tooMany.RetryAfter).Msg("accrual rate limit")
					return err
				}
				if errors.Is(err, ErrNotFound) {
					return nil
				}
				log.Error().Err(err).Str("order", order.Number).Msg("accrual request")
				return nil
			}

			// маппинг статусов: REGISTERED → PROCESSING, остальные совпадают
			status := mapStatus(ar.Status)

			// обновляем только если статус изменился
			if status != order.Status {
				if err := w.repo.UpdateOrderStatus(ctx, order.Number, status, ar.Accrual); err != nil {
					log.Error().Err(err).Str("order", order.Number).Msg("update order")
				}
			}
			return nil
		})
	}

	// если был 429 — спим RetryAfter перед возвратом, чтобы следующий произошёл уже после паузы.
	if err := g.Wait(); err != nil {
		var tooMany *ErrTooManyRequests
		if errors.As(err, &tooMany) {
			select {
			case <-ctx.Done():
			case <-time.After(tooMany.RetryAfter):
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
