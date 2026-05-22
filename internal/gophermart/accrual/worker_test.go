package accrual

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage/mocks"
	"go.uber.org/mock/gomock"
)

func TestWorker_processOrder(t *testing.T) {
	// accrual сервер возвращает PROCESSED + 500 баллов
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"order":"123","status":"PROCESSED","accrual":500}`))
	}))
	defer srv.Close()

	ctrl := gomock.NewController(t)
	repo := mocks.NewMockRepository(ctrl)

	// воркер получит один pending заказ
	repo.EXPECT().GetPendingOrders(gomock.Any()).
		Return([]models.Order{{Number: "123", Status: models.StatusNew}}, nil)

	// и обновит его статус на PROCESSED с accrual 500
	repo.EXPECT().UpdateOrderStatus(gomock.Any(), "123", models.StatusProcessed, 500.0).
		Return(nil)

	client := NewClient(srv.URL)
	worker := NewWorker(client, repo, WithInterval(time.Hour))

	worker.processOrder(context.Background())
}

func TestWorker_processOrder_NoOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockRepository(ctrl)

	repo.EXPECT().GetPendingOrders(gomock.Any()).Return(nil, nil)

	client := NewClient("http://localhost")
	worker := NewWorker(client, repo)

	worker.processOrder(context.Background())
}

func TestWorker_Run_Cancel(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockRepository(ctrl)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // сразу отменяем

	client := NewClient("http://localhost")
	worker := NewWorker(client, repo, WithInterval(time.Hour))

	// Run должен сразу выйти по отменённому контексту
	worker.Run(ctx)
}
