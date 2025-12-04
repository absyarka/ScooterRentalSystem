package scooters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type ScooterData struct {
	ID     string `json:"id"`
	ZoneID string `json:"zone_id"`
	Charge int    `json:"charge"`
}

// CircuitBreaker для отслеживания ошибок
type CircuitBreaker struct {
	maxFailures  int
	resetTimeout time.Duration
	failures     int
	lastFailTime time.Time
	state        string // "closed", "open", "half-open"
	mu           sync.RWMutex
}

func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        "closed",
	}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Проверяем состояние
	if cb.state == "open" {
		if time.Since(cb.lastFailTime) > cb.resetTimeout {
			cb.state = "half-open"
			cb.failures = 0
		} else {
			return errors.New("circuit breaker is open")
		}
	}

	err := fn()
	if err != nil {
		cb.failures++
		cb.lastFailTime = time.Now()
		if cb.failures >= cb.maxFailures {
			cb.state = "open"
		}
		return err
	}

	// Успешный вызов - сбрасываем счетчик
	if cb.state == "half-open" {
		cb.state = "closed"
	}
	cb.failures = 0
	return nil
}

type Client struct {
	baseURL        string
	client         *http.Client
	circuitBreaker *CircuitBreaker
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 500 * time.Millisecond,
		},
		circuitBreaker: NewCircuitBreaker(10, 30*time.Second),
	}
}

func (c *Client) GetScooterData(ctx context.Context, id string) (ScooterData, error) {
	if id == "" {
		return ScooterData{}, errors.New("id is required")
	}

	var data ScooterData
	var lastErr error

	// Retry политика: 3 попытки с exponential backoff
	retries := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond}

	err := c.circuitBreaker.Call(func() error {
		for i := 0; i <= len(retries); i++ {
			if i > 0 {
				// Exponential backoff
				time.Sleep(retries[i-1])
			}

			url := fmt.Sprintf("%s/scooter-data?id=%s", c.baseURL, id)
			req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				lastErr = fmt.Errorf("create request: %w", err)
				continue
			}

			resp, err := c.client.Do(req)
			if err != nil {
				lastErr = fmt.Errorf("do request (attempt %d): %w", i+1, err)
				continue
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				lastErr = fmt.Errorf("unexpected status code: %d (attempt %d)", resp.StatusCode, i+1)
				continue
			}

			if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
				lastErr = fmt.Errorf("decode response: %w", err)
				continue
			}

			// Успех!
			return nil
		}
		return lastErr
	})

	if err != nil {
		return ScooterData{}, err
	}

	return data, nil
}
