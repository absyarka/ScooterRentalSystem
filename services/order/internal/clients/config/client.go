package config

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Map struct {
	PriceCoeffSettings struct {
		Surge             int     `json:"surge"`
		LowChargeDiscount float64 `json:"low_charge_discount"`
	} `json:"price_coeff_settings"`
}

type cacheEntry struct {
	value     Map
	expiresAt time.Time
}

type Client struct {
	baseURL string
	client  *http.Client
	cache   *cacheEntry
	ttl     time.Duration
}

func NewClient(baseURL string) *Client {
	c := &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 500 * time.Millisecond,
		},
		cache: nil,
		ttl:   1 * time.Minute,
	}

	// Запускаем фоновое обновление кэша каждую минуту
	go c.backgroundRefresh()

	return c
}

func (c *Client) backgroundRefresh() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		// Пытаемся обновить кэш
		// GetConfigs возвращает дефолтные значения при ошибке, поэтому ошибку можно игнорировать
		if _, err := c.GetConfigs(context.Background()); err != nil {
			// Ошибка уже обработана внутри GetConfigs через fallback к дефолтным значениям
			continue
		}
	}
}

func (c *Client) GetConfigs(ctx context.Context) (Map, error) {
	now := time.Now()
	if c.cache != nil && !now.After(c.cache.expiresAt) {
		return c.cache.value, nil
	}

	url := fmt.Sprintf("%s/configs", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return c.getDefaultConfig(), nil
	}

	resp, err := c.client.Do(req)
	if err != nil {
		// Fallback: дефолтные значения
		return c.getDefaultConfig(), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.getDefaultConfig(), nil
	}

	var data Map
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return c.getDefaultConfig(), nil
	}

	c.cache = &cacheEntry{
		value:     data,
		expiresAt: now.Add(c.ttl),
	}

	return data, nil
}

func (c *Client) getDefaultConfig() Map {
	var cfg Map
	cfg.PriceCoeffSettings.Surge = 2
	cfg.PriceCoeffSettings.LowChargeDiscount = 0.75
	return cfg
}
