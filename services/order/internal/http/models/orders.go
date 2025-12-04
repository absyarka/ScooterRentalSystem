package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

type OrderCreateRequest struct {
	OfferID        string `json:"offer_id" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (o *OrderCreateRequest) Validate() error {
	if o.OfferID == "" {
		return errors.New("offer_id is required")
	}
	if o.IdempotencyKey == "" {
		return errors.New("idempotency_key is required")
	}
	return nil
}

type OrderCreateResponse struct {
	ID        string    `json:"id"`
	OfferID   string    `json:"offer_id"`
	StartTime time.Time `json:"start_time"`
	Status    string    `json:"status"`
}

func (o *OrderCreateResponse) String() (string, error) {
	jsonBytes, err := json.Marshal(o)
	if err != nil {
		return "", fmt.Errorf("marshal order create response: %w", err)
	}
	return string(jsonBytes), nil
}

func OrderCreateResponseFromModel(order models.OrderData) OrderCreateResponse {
	return OrderCreateResponse{
		ID:        order.ID,
		OfferID:   order.OfferID,
		StartTime: order.StartTime,
		Status:    order.Status.String(),
	}
}

type OrderFinishRequest struct {
	OrderID        string `json:"order_id" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (o *OrderFinishRequest) Validate() error {
	if o.IdempotencyKey == "" {
		return errors.New("idempotency_key is required")
	}
	if o.OrderID == "" {
		return errors.New("order_id is required")
	}
	return nil
}

type OrderFinishResponse struct {
	OrderID string `json:"order_id"`
}

func (o *OrderFinishResponse) String() (string, error) {
	jsonBytes, err := json.Marshal(o)
	if err != nil {
		return "", fmt.Errorf("marshal order finish response: %w", err)
	}
	return string(jsonBytes), nil
}

type ActiveOrderResponse struct {
	ID             string    `json:"id"`
	StartTime      time.Time `json:"start_time"`
	ScooterID      string    `json:"scooter_id"`
	ZoneID         string    `json:"zone_id"`
	PricePerMinute int       `json:"price_per_minute"`
	PriceUnlock    int       `json:"price_unlock"`
	Deposit        int       `json:"deposit"`
	CurrentPrice   float64   `json:"current_price"`
}

func ActiveOrderResponseFromModel(order models.ActiveOrderData) ActiveOrderResponse {
	return ActiveOrderResponse{
		ID:             order.ID,
		StartTime:      order.StartTime,
		ScooterID:      order.ScooterID,
		ZoneID:         order.ZoneID,
		PricePerMinute: order.PricePerMinute,
		PriceUnlock:    order.PriceUnlock,
		Deposit:        order.Deposit,
		CurrentPrice:   order.CurrentPrice,
	}
}
