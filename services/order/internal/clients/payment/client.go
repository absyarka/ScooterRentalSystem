package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var ErrInvalidUserID = errors.New("user_id is required")

type Debt struct {
	UserID  string
	OrderID string
	Amount  int
	Created time.Time
}

type InMemoryDebtStorage struct {
	debts []Debt
}

func NewInMemoryDebtStorage() *InMemoryDebtStorage {
	return &InMemoryDebtStorage{
		debts: make([]Debt, 0),
	}
}

func (s *InMemoryDebtStorage) AddDebt(d Debt) error {
	s.debts = append(s.debts, d)
	return nil
}

type Client struct {
	baseURL     string
	client      *http.Client
	debtStorage *InMemoryDebtStorage
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 500 * time.Millisecond,
		},
		debtStorage: NewInMemoryDebtStorage(),
	}
}

type moneyRequest struct {
	UserID  string `json:"user_id"`
	OrderID string `json:"order_id"`
	Amount  int    `json:"amount"`
}

// makeMoneyRequest - общая функция для выполнения денежных операций
func (c *Client) makeMoneyRequest(endpoint, userID, orderID string, amount int) error {
	if userID == "" {
		return ErrInvalidUserID
	}

	reqBody := moneyRequest{
		UserID:  userID,
		OrderID: orderID,
		Amount:  amount,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return c.addDebt(userID, orderID, amount)
	}

	url := fmt.Sprintf("%s/%s", c.baseURL, endpoint)
	req, err := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return c.addDebt(userID, orderID, amount)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		// Fallback: навешивание долга
		return c.addDebt(userID, orderID, amount)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.addDebt(userID, orderID, amount)
	}

	return nil
}

func (c *Client) HoldMoneyForOrder(userID, orderID string, amount int) error {
	return c.makeMoneyRequest("hold-money-for-order", userID, orderID, amount)
}

func (c *Client) ClearMoneyForOrder(userID, orderID string, amount int) error {
	return c.makeMoneyRequest("clear-money-for-order", userID, orderID, amount)
}

func (c *Client) addDebt(userID, orderID string, amount int) error {
	debt := Debt{
		UserID:  userID,
		OrderID: orderID,
		Amount:  amount,
		Created: time.Now(),
	}
	return c.debtStorage.AddDebt(debt)
}
