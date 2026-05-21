package service

import (
	"context"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
)

// Service описывает бизнес-логику системы лояльности
type Service interface {
	//Auth
	Register(ctx context.Context, login string, password string) (token string, err error)
	Login(ctx context.Context, login, password string) (token string, err error)

	//Orders
	SubmitOrder(ctx context.Context, userID int64, number string) error
	GetOrders(ctx context.Context, userID int64) ([]models.Order, error)

	//Balance
	GetBalance(ctx context.Context, userID int64) (*models.Balance, error)
	Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error
	GetWithdrawals(ctx context.Context, userID int64) ([]models.Withdrawal, error)
}
