package models

import "errors"

// Balance представляет баланс пользователя в системе лояльности
type Balance struct {
	Current   float64 `json:"current"`   // текущий баланс
	Withdrawn float64 `json:"withdrawn"` // всего списано за всё время
}

// Ошибки баланса
var (
	ErrInsufficientBalance = errors.New("недостаточно баллов на счёте")
)
