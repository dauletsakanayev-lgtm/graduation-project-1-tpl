package storage

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewPostgresDB создаёт подключение к PostgreSQL и применяет миграцию схемы.
func NewPostgresDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// migrate создаёт таблицы users, orders, withdrawals если их нет
func migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
				CREATE TABLE IF NOT EXISTS users (
					id BIGSERIAL PRIMARY KEY,
					login VARCHAR(256) NOT NULL UNIQUE,
					password BYTEA NOT NULL,
					created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

				CREATE TABLE IF NOT EXISTS orders(
					id BIGSERIAL PRIMARY KEY,
					user_id BIGINT NOT NULL REFERENCES users(id),
					number VARCHAR(64) NOT NULL UNIQUE,
					status VARCHAR(16) NOT NULL DEFAULT 'NEW',
					accrual NUMERIC(15,2) NOT NULL DEFAULT 0,
					uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);				
				CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
				CREATE INDEX IF NOT EXISTS idx_orders_pending
					ON orders(status) WHERE status IN ('NEW', 'PROCESSING');

				CREATE TABLE IF NOT EXISTS withdrawals(
					id BIGSERIAL PRIMARY KEY,
					user_id BIGINT NOT NULL REFERENCES users(id),
					order_number VARCHAR(64) NOT NULL,
					sum NUMERIC(15,2) NOT NULL,
					processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
				CREATE INDEX IF NOT EXISTS idx_withdrawals_user_id ON withdrawals(user_id)
	`)
	return err
}
