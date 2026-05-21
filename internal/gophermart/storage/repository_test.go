package storage

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUser_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery("INSERT INTO users").
		WithArgs("user1", []byte("hash")).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(42)))

	repo := NewPostgresRepository(db)
	id, err := repo.CreateUser(context.Background(), "user1", []byte("hash"))

	require.NoError(t, err)
	assert.Equal(t, int64(42), id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByLogin_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "login", "password", "created_at"}).
		AddRow(int64(1), "user1", []byte("hash"), time.Now())

	mock.ExpectQuery("SELECT id, login, password, created_at FROM users").
		WithArgs("user1").
		WillReturnRows(rows)

	repo := NewPostgresRepository(db)
	user, err := repo.GetUserByLogin(context.Background(), "user1")

	require.NoError(t, err)
	assert.Equal(t, int64(1), user.ID)
	assert.Equal(t, "user1", user.Login)
}

func TestGetBalance_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery(`SELECT COALESCE\(SUM\(accrual\),0\) FROM orders`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(500.0))

	mock.ExpectQuery(`SELECT COALESCE\(SUM\(sum\),0\) FROM withdrawals`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(100.0))

	repo := NewPostgresRepository(db)
	balance, err := repo.GetBalance(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, 400.0, balance.Current)
	assert.Equal(t, 100.0, balance.Withdrawn)
}

func TestCreateOrder_Success(t *testing.T) {

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec("INSERT INTO orders").
		WithArgs(int64(1), "12345").
		WillReturnResult(sqlmock.NewResult(1, 1))

	repo := NewPostgresRepository(db)
	err = repo.CreateOrder(context.Background(), 1, "12345")

	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetOrderByNumber_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "user_id", "number", "status", "accrual", "upload_at"}).
		AddRow(int64(1), int64(10), "123", "New", 0.0, time.Now())

	mock.ExpectQuery("SELECT (.+) FROM orders WHERE number").
		WithArgs("123").
		WillReturnRows(rows)

	repo := NewPostgresRepository(db)
	order, err := repo.GetOrderByNumber(context.Background(), "123")

	require.NoError(t, err)
	assert.Equal(t, "123", order.Number)
	assert.Equal(t, int64(10), order.UserID)
}

func TestGetOrderByUserID_success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "user_id", "nmber", "status", "accrual", "uploaded_at"}).
		AddRow(int64(1), int64(10), "123", "New", 0.0, time.Now()).
		AddRow(int64(2), int64(10), "456", "PROCCESSED", 100.0, time.Now())

	mock.ExpectQuery("SELECT (.+) FROM orders").
		WithArgs(int64(10)).
		WillReturnRows(rows)

	repo := NewPostgresRepository(db)
	orders, err := repo.GetOrdersByUserID(context.Background(), 10)

	require.NoError(t, err)
	assert.Len(t, orders, 2)
}

func TestUpdateOrderStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectExec("UPDATE orders").
		WithArgs("PROCESSED", 150.5, "123").
		WillReturnResult(sqlmock.NewResult(0, 1))

	repo := NewPostgresRepository(db)
	err = repo.UpdateOrderStatus(context.Background(), "123", "PROCESSED", 150.5)

	require.NoError(t, err)
}

func TestGetPendingOrders_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "user_id", "number", "status", "accrual", "uploaded_at"}).
		AddRow(int64(1), int64(10), "123", "NEW", 0.0, time.Now())

	mock.ExpectQuery("SELECT (.+) FROM orders WHERE status IN").
		WillReturnRows(rows)

	repo := NewPostgresRepository(db)
	orders, err := repo.GetPendingOrders(context.Background())

	require.NoError(t, err)
	assert.Len(t, orders, 1)
}

func TestGetWithdrawalsByUserID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "user_id", "order_nimber", "sum", "processed_at"}).
		AddRow(int64(1), int64(10), "123", 50.0, time.Now())

	mock.ExpectQuery("SELECT (.+) FROM withdrawals").
		WithArgs(int64(10)).
		WillReturnRows(rows)

	repo := NewPostgresRepository(db)
	withdrawals, err := repo.GetWithdrawalsByUserID(context.Background(), 10)

	require.NoError(t, err)
	assert.Len(t, withdrawals, 1)
}

func TestCreateWithdrawal_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mock.ExpectBegin()

	mock.ExpectQuery(`SELECT COALESCE\(SUM\(accrual\)`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(500.0))

	mock.ExpectQuery(`SELECT COALESCE\(SUM\(sum\)`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(100.0))

	mock.ExpectExec("INSERT INTO withdrawals").
		WithArgs(int64(1), "12345", 200.0).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()

	repo := NewPostgresRepository(db)
	err = repo.CreateWithdrawal(context.Background(), 1, "12345", 200.0)

	require.NoError(t, err)
}
