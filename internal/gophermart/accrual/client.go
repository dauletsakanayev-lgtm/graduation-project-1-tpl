package accrual

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// AccrualResponse — ответ от внешней системы расчёта
type AccrualResponse struct {
	Order   string  `json:"order"`
	Status  string  `json:"status"`
	Accrual float64 `json:"accrual"`
}

// AccrualResponse — ответ от внешней системы расчёта
type ErrTooManyRequests struct {
	RetryAfter time.Duration
}

func (e *ErrTooManyRequests) Error() string {
	return fmt.Sprintf("too many requests, retry after %v", e.RetryAfter)
}

// ErrNotFound — заказ не зарегистрирован в accrual системе
var ErrNotFound = errors.New("order not registered")

// Client — HTTP клиент к accrual системе
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient создаёт нового клиента
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// GetOrderAccrual запрашивает информацию о начислениях по заказу
func (c *Client) GetOrderAccrual(number string) (*AccrualResponse, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseURL, number)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var ar AccrualResponse
		if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
			return nil, err
		}
		return &ar, nil
	case http.StatusNoContent:
		return nil, ErrNotFound
	case http.StatusTooManyRequests:
		retryAfter := 60 * time.Second
		if h := resp.Header.Get("Retry-After"); h != "" {
			if sec, err := strconv.Atoi(h); err == nil {
				retryAfter = time.Duration(sec) * time.Second
			}
		}
		return nil, &ErrTooManyRequests{RetryAfter: retryAfter}
	default:
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}
}
