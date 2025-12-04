package models

import (
	"errors"
	"time"
)

const (
	CancelThreshold = 5 * time.Second
)

type OrderStatus string

func (o OrderStatus) String() string {
	return string(o)
}

const (
	OrderStatusActive   OrderStatus = "active"
	OrderStatusFinished OrderStatus = "finished"
	OrderStatusCanceled OrderStatus = "canceled"
)

var (
	ErrOrderNotActive       = errors.New("order is not active")
	ErrOrderAlreadyFinished = errors.New("order already finished")
)

// OrderData представляет заказ аренды самоката
type OrderData struct {
	ID         string      `json:"id"`
	StartTime  time.Time   `json:"start_time"`
	FinishTime *time.Time  `json:"finish_time,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
	Status     OrderStatus `json:"status"`

	// taken from offer:

	OfferID        string      `json:"offer_id"`
	UserID         string      `json:"user_id"`
	ScooterID      string      `json:"scooter_id"`
	ZoneID         string      `json:"zone_id"`
	PricePerMinute int         `json:"price_per_minute"`
	PriceUnlock    int         `json:"price_unlock"`
	Deposit        int         `json:"deposit"`
	OfferCreatedAt time.Time   `json:"offer_created_at"`
	OfferExpiresAt time.Time   `json:"offer_expires_at"`
	OfferStatus    OfferStatus `json:"offer_status"`
}

func (o OrderData) CalculateCurrentPrice() float64 {
	return float64(o.PriceUnlock) + float64(o.PricePerMinute)/60*float64(time.Since(o.StartTime).Seconds())
}

type ActiveOrderData struct {
	ID             string    `json:"id"`
	StartTime      time.Time `json:"start_time"`
	ScooterID      string    `json:"scooter_id"`
	ZoneID         string    `json:"zone_id"`
	PricePerMinute int       `json:"price_per_minute"`
	PriceUnlock    int       `json:"price_unlock"`
	Deposit        int       `json:"deposit"`
	CurrentPrice   float64   `json:"current_price"`
}
