package models

import (
	"errors"
	"time"
)

// OrderStatus описывает статус обработки заказа
type OrderStatus string

const (
	StatusNew        OrderStatus = "NEW"
	StatusProcessing OrderStatus = "PROCESSING"
	StatusInvalid    OrderStatus = "INVALID"
	StatusProcessed  OrderStatus = "PROCESSED"
)

// Order представляет заказ пользователя в системе лояльности
type Order struct {
	ID         int64       `json:"-"`
	UserID     int64       `json:"-"`
	Number     string      `json:"number"`
	Status     OrderStatus `json:"status"`
	Accrual    float64     `json:"accrual,omitempty"`
	UploadedAt time.Time   `json:"uploaded_at"`
}

// Ошибки заказов
var (
	ErrInvalidOrderNumber = errors.New("неверный формат номера заказа")
	ErrOrderAlreadyByUser = errors.New("заказ уже загружен этим пользователем")
	ErrOrderByAnotherUser = errors.New("заказ уже загружен другим пользователем")
)
