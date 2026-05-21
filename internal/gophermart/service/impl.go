package service

import (
	"context"
	"errors"
	"time"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// gophermartService — реализация Service
type gophermartService struct {
	repo      storage.Repository
	jwtSecret []byte
}

// New создаёт новый сервис
func New(repo storage.Repository, jwtSecret string) Service {
	return &gophermartService{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

// Claims — данные внутри JWT токена
type Claims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"user_id"`
}

// generateToken создаёт JWT токен на 3 часа
func (s *gophermartService) generateToken(userID int64) (string, error) {
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(3 * time.Hour)),
		},
		UserID: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// Register регистрирует нового пользователя
func (s *gophermartService) Register(ctx context.Context, login, password string) (string, error) {
	if login == "" || password == "" {
		return "", errors.New("login and password required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	userID, err := s.repo.CreateUser(ctx, login, hash)
	if err != nil {
		return "", err
	}
	return s.generateToken(userID)
}

// Login проверяет логин/пароль и возвращает токен
func (s *gophermartService) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.repo.GetUserByLogin(ctx, login)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		return "", models.ErrInvalidCredentials
	}

	return s.generateToken(user.ID)
}

// SubmitOrder загружает новый заказ
func (s *gophermartService) SubmitOrder(ctx context.Context, userID int64, number string) error {
	if !ValidLuhn(number) {
		return models.ErrInvalidOrderNumber
	}
	return s.repo.CreateOrder(ctx, userID, number)
}

// GetOrders возвращает список заказов пользователя
func (s *gophermartService) GetOrders(ctx context.Context, userID int64) ([]models.Order, error) {
	return s.repo.GetOrdersByUserID(ctx, userID)
}

// GetBalance возвращает текущий баланс
func (s *gophermartService) GetBalance(ctx context.Context, userID int64) (*models.Balance, error) {
	return s.repo.GetBalance(ctx, userID)
}

// Withdraw списывает баллы
func (s *gophermartService) Withdraw(ctx context.Context, userID int64, orderNumber string, sum float64) error {
	if !ValidLuhn(orderNumber) {
		return models.ErrInvalidOrderNumber
	}
	return s.repo.CreateWithdrawal(ctx, userID, orderNumber, sum)
}

// GetWithdrawals возвращает историю списаний
func (s *gophermartService) GetWithdrawals(ctx context.Context, userID int64) ([]models.Withdrawal, error) {
	return s.repo.GetWithdrawalsByUserID(ctx, userID)
}
