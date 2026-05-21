package accrual

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOrderAccrual(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		retryAfter  string
		body        string
		wantAccrual *AccrualResponse
		wantErr     bool
		wantErrType error
		wantTooMany bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body:       `{"order": "123", "status":"PROCESSED", "accrual": 100.5}`,
			wantAccrual: &AccrualResponse{
				Order:   "123",
				Status:  "PROCESSED",
				Accrual: 100.5,
			},
		},
		{
			name:        "not registered",
			statusCode:  http.StatusNoContent,
			wantErr:     true,
			wantErrType: ErrNotFound,
		},
		{
			name:        "too many requests",
			statusCode:  http.StatusTooManyRequests,
			retryAfter:  "30",
			wantErr:     true,
			wantTooMany: true,
		},
		{
			name:       "server error",
			statusCode: http.StatusInternalServerError,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.retryAfter != "" {
					w.Header().Set("Retry-After", tt.retryAfter)
				}
				w.WriteHeader(tt.statusCode)
				if tt.body != "" {
					w.Write([]byte(tt.body))
				}
			}))
			defer srv.Close()

			client := NewClient(srv.URL)
			got, err := client.GetOrderAccrual("123")

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrType != nil {
					assert.ErrorIs(t, err, tt.wantErrType)
				}
				if tt.wantErr {
					require.Error(t, err)
					if tt.wantErrType != nil {
						assert.ErrorIs(t, err, tt.wantErrType)
					}
					if tt.wantTooMany {
						var tooMany *ErrTooManyRequests
						assert.True(t, errors.As(err, &tooMany))
					}
				} else {
					require.NoError(t, err)
					assert.Equal(t, tt.wantAccrual, got)
				}
			}
		})
	}
}
