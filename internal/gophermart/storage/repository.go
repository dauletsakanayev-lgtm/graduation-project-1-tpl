package storage

import (
	"context"
	"database/sql"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgresRepository реализует Repository через PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository создаёт новый репозиторий
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// CreateUser создаёт нового пользователя, возвращает его ID
func (r *PostgresRepository) CreateUser(ctx context.Context, login string, passwordHash []byte) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (login, password) VALUES ($1,$2) RETURNING id`,
		login, passwordHash,
	).Scan(&id)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return 0, models.ErrUserAlreadyExists
		}
		return 0, err
	}
	return id, nil
}

// GetUserByLogin возвращает пользователя по логину
func (r *PostgresRepository) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, login, password, created_at FROM users WHERE login = $1`,
		login,
	).Scan(&u.ID, &u.Login, &u.PasswordHash, &u.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, models.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// CreateOrder создаёт новый заказ
func (r *PostgresRepository) CreateOrder(ctx context.Context, userID int64, number string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO orders (user_id, number) VALUES($1,$2)`,
		userID, number,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			// проверяем кто загружал заказ
			existing, getErr := r.GetOrderByNumber(ctx, number)
			if getErr != nil {
				return getErr
			}

			if existing.UserID == userID {
				return models.ErrOrderAlreadyByUser
			}
			return models.ErrOrderByAnotherUser
		}
		return err
	}
	return nil
}

// GetOrderByNumber возвращает заказ по номеру
func (r *PostgresRepository) GetOrderByNumber(ctx context.Context, number string) (*models.Order, error) {
	var o models.Order
	var status string
	err := r.db.QueryRowContext(ctx,
		`SELECT id,user_id,number,status,accrual,uploaded_at FROM orders
				WHERE number = $1`,
		number,
	).Scan(&o.ID, &o.UserID, &o.Number, &status, &o.Accrual, &o.UploadedAt)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	o.Status = models.OrderStatus(status)
	return &o, nil
}

// GetOrdersByUserID возвращает все заказы пользователя
func (r *PostgresRepository) GetOrdersByUserID(ctx context.Context, userID int64) ([]models.Order, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, number,status,accrual,uploaded_at FROM orders
					WHERE user_id = $1 ORDER BY uploaded_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		var status string
		if err := rows.Scan(&o.ID, &o.UserID, &o.Number, &status, &o.Accrual, &o.UploadedAt); err != nil {
			return nil, err
		}
		o.Status = models.OrderStatus(status)
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// UpdateOrderStatus обновляет статус и сумму начисления заказа
func (r *PostgresRepository) UpdateOrderStatus(ctx context.Context, number string, status models.OrderStatus, accrual float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE orders SET status = $1, accrual = $2 WHERE number =$3`,
		string(status), accrual, number,
	)
	return err
}

// GetPendingOrders возвращает заказы со статусом NEW или PROCESSING
func (r *PostgresRepository) GetPendingOrders(ctx context.Context) ([]models.Order, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, number, status, accrual, uploaded_at FROM orders
			WHERE status IN ('NEW','PROCESSING')`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		var status string
		if err := rows.Scan(&o.ID, &o.UserID, &o.Number, &status, &o.Accrual, &o.UploadedAt); err != nil {
			return nil, err
		}
		o.Status = models.OrderStatus(status)
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// GetBalance возвращает текущий баланс пользователя.
// current = SUM(accrual для PROCESSED заказов) - SUM(withdrawals.sum)
func (r *PostgresRepository) GetBalance(ctx context.Context, userID int64) (*models.Balance, error) {
	var accrual, withdrawn float64

	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(accrual),0) FROM orders
			WHERE user_id = $1 AND status = 'PROCESSED'`,
		userID,
	).Scan(&accrual)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(sum),0) FROM withdrawals WHERE user_id = $1`,
		userID,
	).Scan(&withdrawn)
	if err != nil {
		return nil, err
	}
	return &models.Balance{
		Current:   accrual - withdrawn,
		Withdrawn: withdrawn,
	}, nil
}

const withdrawalMaxRetries = 3

// CreateWithdrawal проводит списание баллов атомарно в транзакции.
// При serialization_failure (40001) от SERIALIZABLE-транзакции попытка повторяется.
func (r *PostgresRepository) CreateWithdrawal(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	var lastErr error
	for attempt := 0; attempt < withdrawalMaxRetries; attempt++ {
		err := r.createWithdrawalTx(ctx, userID, orderNumber, sum)
		if err == nil {
			return nil
		}

		// бизнес-ошибки и отмены не ретраим
		if errors.Is(err, models.ErrInsufficientBalance) {
			return err
		}
		if ctx.Err() != nil {
			return err
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.SerializationFailure {
			lastErr = err
			// случайный бэк-офф, чтобы конкурирующие транзакции не столкнулись повторно
			jitter := time.Duration(rand.IntN(50)) * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(jitter):
			}
			continue
		}

		return err
	}
	return lastErr
}

func (r *PostgresRepository) createWithdrawalTx(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// SERIALIZABLE гарантирует изоляцию: конкурентные списания получат
	// ошибку сериализации и будут повторены выше.
	var accrual, withdrawn float64
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(accrual),0) FROM orders
            WHERE user_id = $1 AND status = 'PROCESSED'`,
		userID,
	).Scan(&accrual)
	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(sum),0) FROM withdrawals
            WHERE user_id = $1`,
		userID,
	).Scan(&withdrawn)
	if err != nil {
		return err
	}

	if accrual-withdrawn < sum {
		return models.ErrInsufficientBalance
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO withdrawals (user_id, order_number, sum) VALUES ($1, $2, $3)`,
		userID, orderNumber, sum,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetWithdrawalsByUserID возвращает все списания пользователя
func (r *PostgresRepository) GetWithdrawalsByUserID(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, order_number, sum, processed_at FROM withdrawals
			WHERE user_id =$1 ORDER BY processed_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var withdrawals []models.Withdrawal
	for rows.Next() {
		var w models.Withdrawal
		if err := rows.Scan(&w.ID, &w.UserID, &w.OrderNumber, &w.Sum, &w.ProcessedAt); err != nil {
			return nil, err
		}
		withdrawals = append(withdrawals, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return withdrawals, nil
}
