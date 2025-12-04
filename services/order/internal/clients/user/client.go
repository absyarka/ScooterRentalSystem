package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Profile struct {
	ID              string `json:"id"`
	HasSubscription bool   `json:"has_subscription"`
	Trusted         bool   `json:"trusted"`
}

var ErrInvalidID = errors.New("id is required")

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 500 * time.Millisecond,
		},
	}
}

func (c *Client) GetUserProfile(ctx context.Context, id string) (Profile, error) {
	if id == "" {
		return Profile{}, ErrInvalidID
	}

	url := fmt.Sprintf("%s/user-profile?id=%s", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Profile{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		// Fallback: жадный прайсинг (без скидок)
		return Profile{
			ID:              id,
			HasSubscription: false,
			Trusted:         false,
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Fallback: жадный прайсинг
		return Profile{
			ID:              id,
			HasSubscription: false,
			Trusted:         false,
		}, nil
	}

	var data Profile
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		// Fallback: жадный прайсинг
		return Profile{
			ID:              id,
			HasSubscription: false,
			Trusted:         false,
		}, nil
	}

	return data, nil
}
