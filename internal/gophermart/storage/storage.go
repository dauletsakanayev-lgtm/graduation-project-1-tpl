package storage

import (
	"context"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
)

// Repository описывает контракт работы с хранилищем
type Repository interface {
	//Users
	CreateUser(ctx context.Context, login string, passwordHash []byte) (int64, error)
	GetUserByLogin(ctx context.Context, login string) (*models.User, error)

	// Orders
	CreateOrder(ctx context.Context, userID int64, number string) error
	GetOrderByNumber(ctx context.Context, number string) (*models.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int64) ([]models.Order, error)
	UpdateOrderStatus(ctx context.Context, number string, status models.OrderStatus, accrual float64) error
	GetPendingOrders(ctx context.Context) ([]models.Order, error)

	// Balance & Withdrawals
	GetBalance(ctx context.Context, userID int64) (*models.Balance, error)
	CreateWithdrawal(ctx context.Context, userID int64, orderNumber string, sum float64) error
	GetWithdrawalsByUserID(ctx context.Context, userID int64) ([]models.Withdrawal, error)
}
