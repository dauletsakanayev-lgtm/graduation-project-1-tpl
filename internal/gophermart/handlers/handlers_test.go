package handlers

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/middleware"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/service/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		userID     int64
		auth       bool
		setupMock  func(svc *mocks.MockService)
		handler    func(h *Handler) http.HandlerFunc
		wantStatus int
	}{
		{
			name:   "Register_Success",
			method: http.MethodPost,
			path:   "/api/user/register",
			body:   `{"login": "u", "password":"p"}`,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Register(gomock.Any(), "u", "p").Return("token", nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Register },
			wantStatus: http.StatusOK,
		},
		{
			name:       "Register_BadJSON",
			method:     http.MethodPost,
			path:       "/api/user/register",
			body:       `not json`,
			setupMock:  func(svc *mocks.MockService) {},
			handler:    func(h *Handler) http.HandlerFunc { return h.Register },
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "Register_Conflict",
			method: http.MethodPost,
			path:   "/api/user/register",
			body:   `{"login" : "u", "password" :"p"}`,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Register(gomock.Any(), "u", "p").
					Return("", models.ErrUserAlreadyExists)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Register },
			wantStatus: http.StatusConflict,
		},
		{
			name:   "Login_Success",
			method: http.MethodPost,
			path:   "/api/user/login",
			body:   `{"login":"u", "password":"p"}`,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Login(gomock.Any(), "u", "p").Return("token", nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Login },
			wantStatus: http.StatusOK,
		},
		{
			name:   "Login_Unauthorized",
			method: http.MethodPost,
			path:   "/api/user/login",
			body:   `{"login":"u","password":"wrong"}`,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Login(gomock.Any(), "u", "wrong").
					Return("", models.ErrInvalidCredentials)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Login },
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "SubmitOrder_Accepted",
			method: http.MethodPost,
			path:   "/api/user/order",
			body:   "12345678903",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().SubmitOrder(gomock.Any(), int64(1), "12345678903").Return(nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.SubmitOrder },
			wantStatus: http.StatusAccepted,
		},
		{
			name:       "SubmitOrder_Unauthorized",
			method:     http.MethodPost,
			path:       "/api/user/orders",
			body:       "12345678903",
			auth:       false,
			setupMock:  func(svc *mocks.MockService) {},
			handler:    func(h *Handler) http.HandlerFunc { return h.SubmitOrder },
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "SubmitOrder_InvalidLuhn",
			method: http.MethodPost,
			path:   "/api/user/orders",
			body:   "1234",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().SubmitOrder(gomock.Any(), int64(1), "1234").
					Return(models.ErrInvalidOrderNumber)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.SubmitOrder },
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:   "SubmitOrder_AlreadyByUser",
			method: http.MethodPost,
			path:   "/api/user/orders",
			body:   "12345678903",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().SubmitOrder(gomock.Any(), int64(1), "12345678903").
					Return(models.ErrOrderAlreadyByUser)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.SubmitOrder },
			wantStatus: http.StatusOK,
		},
		{
			name:   "GetOrders_NoContent",
			method: http.MethodGet,
			path:   "/api/user/orders",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().GetOrders(gomock.Any(), int64(1)).Return(nil, nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.GetOrders },
			wantStatus: http.StatusNoContent,
		},
		{
			name:   "GetOrders_Success",
			method: http.MethodGet,
			path:   "/api/user/orders",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().GetOrders(gomock.Any(), int64(1)).
					Return([]models.Order{{Number: "123", Status: "New"}}, nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.GetOrders },
			wantStatus: http.StatusOK,
		},
		{
			name:   "GetBalance_Success",
			method: http.MethodGet,
			path:   "/api/user/balance",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().GetBalance(gomock.Any(), int64(1)).
					Return(&models.Balance{Current: 100, Withdrawn: 50}, nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.GetBalance },
			wantStatus: http.StatusOK,
		},
		{
			name:   "Withdraw_Insufficient",
			method: http.MethodPost,
			path:   "/api/user/balance/withdraw",
			body:   `{"order" : "12345678903", "sum": 100}`,
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Withdraw(gomock.Any(), int64(1), "12345678903", 100.0).
					Return(models.ErrInsufficientBalance)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Withdraw },
			wantStatus: http.StatusPaymentRequired,
		},
		{
			name:   "Withdraw_Success",
			method: http.MethodPost,
			path:   "/api/user/balance/withdraw",
			body:   `{"order": "12345678903", "sum" :50}`,
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().Withdraw(gomock.Any(), int64(1), "12345678903", 50.0).
					Return(nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.Withdraw },
			wantStatus: http.StatusOK,
		},
		{
			name:   "GetWithdrawals_NoContent",
			method: http.MethodGet,
			path:   "/api/user/withdrawals",
			userID: 1,
			auth:   true,
			setupMock: func(svc *mocks.MockService) {
				svc.EXPECT().GetWithdrawals(gomock.Any(), int64(1)).Return(nil, nil)
			},
			handler:    func(h *Handler) http.HandlerFunc { return h.GetWithdrawals },
			wantStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			svc := mocks.NewMockService(ctrl)
			tt.setupMock(svc)

			h := New(svc)

			var bodyReader *bytes.Reader
			if tt.body != "" {
				bodyReader = bytes.NewReader([]byte(tt.body))
			} else {
				bodyReader = bytes.NewReader(nil)
			}

			req := httptest.NewRequest(tt.method, tt.path, bodyReader)
			if strings.Contains(tt.body, "{") {
				req.Header.Set("Content-Type", "application/json")
			}

			// для защищённых эндпоинтов добавляем userID в контекст
			if tt.auth {
				ctx := middleware.SetUserID(req.Context(), tt.userID)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			tt.handler(h)(rr, req)

			assert.Equal(t, tt.wantStatus, rr.Code)
		})
	}

	//чтобы импорты не ругались
	_ = errors.New
	_ = context.Background
}
