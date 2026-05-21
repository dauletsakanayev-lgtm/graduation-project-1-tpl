package models

import (
	"errors"
	"time"
)

// User представляет пользователя системы лояльности
type User struct {
	ID           int64
	Login        string
	PasswordHash []byte
	CreatedAt    time.Time
}

// Ошибки аутентификации
var (
	ErrUserAlreadyExists  = errors.New("пользователь уже существует")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
)
