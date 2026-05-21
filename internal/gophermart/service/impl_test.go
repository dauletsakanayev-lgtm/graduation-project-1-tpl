package service

import (
	"context"
	"testing"

	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/models"
	"github.com/dauletsakanayev-lgtm/graduation-project-1-tpl/internal/gophermart/storage/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

func TestService(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	test := []struct {
		name      string
		setupMock func(repo *mocks.MockRepository)
		action    func(svc Service) error
		wantErr   error
		wantNoErr bool
	}{
		{
			name: "Register_Success",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().CreateUser(gomock.Any(), "user1", gomock.Any()).Return(int64(42), nil)
			},
			action: func(svc Service) error {
				_, err := svc.Register(context.Background(), "user1", "password")
				return err
			},
			wantNoErr: true,
		},
		{
			name:      "Register_EmptyCredentials",
			setupMock: func(repo *mocks.MockRepository) {},
			action: func(svc Service) error {
				_, err := svc.Register(context.Background(), "", "")
				return err
			},
			wantErr: nil, //просто ошибка
		},
		{
			name: "Register_UserExists",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().CreateUser(gomock.Any(), "user1", gomock.Any()).
					Return(int64(0), models.ErrUserAlreadyExists)
			},
			action: func(svc Service) error {
				_, err := svc.Register(context.Background(), "user1", "password")
				return err
			},
			wantErr: models.ErrUserAlreadyExists,
		},
		{
			name: "Login_Success",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().GetUserByLogin(gomock.Any(), "user1").
					Return(&models.User{ID: 1, Login: "user1", PasswordHash: hash}, nil)
			},
			action: func(svc Service) error {
				_, err := svc.Login(context.Background(), "user1", "password")
				return err
			},
			wantNoErr: true,
		},
		{
			name: "Login_WronPassword",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().GetUserByLogin(gomock.Any(), "user1").
					Return(&models.User{ID: 1, Login: "user1", PasswordHash: hash}, nil)
			},
			action: func(svc Service) error {
				_, err := svc.Login(context.Background(), "user1", "wrong")
				return err
			},
			wantErr: models.ErrInvalidCredentials,
		},
		{
			name:      "SubmitOrder_invalidLuhn",
			setupMock: func(repo *mocks.MockRepository) {},
			action: func(svc Service) error {
				return svc.SubmitOrder(context.Background(), 1, "1234")
			},
			wantErr: models.ErrInvalidOrderNumber,
		},
		{
			name: "SubmitOrder_Success",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().CreateOrder(gomock.Any(), int64(1), "12345678903").Return(nil)
			},
			action: func(svc Service) error {
				return svc.SubmitOrder(context.Background(), 1, "12345678903")
			},
			wantNoErr: true,
		},
		{
			name: "Withdraw_InsufficientBalance",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().CreateWithdrawal(gomock.Any(), int64(1), "12345678903", 100.0).
					Return(models.ErrInsufficientBalance)
			},
			action: func(svc Service) error {
				return svc.Withdraw(context.Background(), 1, "12345678903", 100.0)
			},
			wantErr: models.ErrInsufficientBalance,
		},
		{
			name: "GetBalance_Success",
			setupMock: func(repo *mocks.MockRepository) {
				repo.EXPECT().GetBalance(gomock.Any(), int64(1)).
					Return(&models.Balance{Current: 500, Withdrawn: 100}, nil)
			},
			action: func(svc Service) error {
				_, err := svc.GetBalance(context.Background(), 1)
				return err
			},
			wantNoErr: true,
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mocks.NewMockRepository(ctrl)
			tt.setupMock(repo)

			svc := New(repo, "secret")
			err := tt.action(svc)

			if tt.wantNoErr {
				assert.NoError(t, err)
			} else if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.Error(t, err)
			}
		})
	}

}
