package zone

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type TariffZone struct {
	ID             string `json:"id"`
	PricePerMinute int    `json:"price_per_minute"`
	PriceUnlock    int    `json:"price_unlock"`
	DefaultDeposit int    `json:"default_deposit"`
}

var ErrInvalidID = errors.New("id is required")

type cacheEntry struct {
	value     TariffZone
	expiresAt time.Time
}

type Client struct {
	baseURL string
	client  *http.Client
	cache   *cacheEntry
	ttl     time.Duration
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 500 * time.Millisecond,
		},
		cache: nil,
		ttl:   10 * time.Minute,
	}
}

func (c *Client) GetTariffZone(ctx context.Context, id string) (TariffZone, error) {
	if id == "" {
		return TariffZone{}, ErrInvalidID
	}

	now := time.Now()
	if c.cache != nil && !now.After(c.cache.expiresAt) && c.cache.value.ID == id {
		return c.cache.value, nil
	}

	url := fmt.Sprintf("%s/tariff-zone-data?id=%s", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return TariffZone{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return TariffZone{}, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return TariffZone{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data TariffZone
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return TariffZone{}, fmt.Errorf("decode response: %w", err)
	}

	c.cache = &cacheEntry{
		value:     data,
		expiresAt: now.Add(c.ttl),
	}

	return data, nil
}
