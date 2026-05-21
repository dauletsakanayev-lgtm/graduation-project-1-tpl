package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func TestAuth(t *testing.T) {
	secret := "test-secret"

	makeToken := func(userID int64, expiresIn time.Duration, key string) string {
		claims := Claims{
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
			},
			UserID: userID,
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		s, _ := token.SignedString([]byte(key))
		return s
	}

	tests := []struct {
		name       string
		setHeader  bool
		setCookie  bool
		token      string
		wantStatus int
		wantUserID int64
	}{
		{
			name:       "valid token in header",
			setHeader:  true,
			token:      makeToken(42, 1*time.Hour, secret),
			wantStatus: http.StatusOK,
			wantUserID: 42,
		},
		{
			name:       "valid token in cookie",
			setCookie:  true,
			token:      makeToken(7, 1*time.Hour, secret),
			wantStatus: http.StatusOK,
			wantUserID: 7,
		},
		{
			name:       "missing token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid token",
			setHeader:  true,
			token:      "garbage.token.value",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "expired token",
			setHeader:  true,
			token:      makeToken(1, -1*time.Hour, secret),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong secret",
			setHeader:  true,
			token:      makeToken(1, 1*time.Hour, "other-secret"),
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUserID int64
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if uid, ok := UserIDFromContext(r.Context()); ok {
					gotUserID = uid
				}
				w.WriteHeader(http.StatusOK)
			})

			handler := Auth(secret)(next)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.setHeader {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			if tt.setCookie {
				req.AddCookie(&http.Cookie{Name: "Authorization", Value: tt.token})
			}

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, tt.wantStatus, rr.Code)
			if tt.wantUserID != 0 {
				assert.Equal(t, tt.wantUserID, gotUserID)
			}
		})
	}

	//чтобы импорты не ругались
	_ = context.Background
}
