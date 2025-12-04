package models

import (
	"errors"
	"time"
)

type OfferStatus string

const (
	LowChargeDiscountThreshold = 20
	OfferExpirationTime        = 5 * time.Minute
)

const (
	OfferStatusActive  OfferStatus = "active"
	OfferStatusExpired OfferStatus = "expired"
	OfferStatusTaken   OfferStatus = "taken"
)

var (
	ErrOfferExpired      = errors.New("offer expired")
	ErrOfferAlreadyTaken = errors.New("offer already taken")
)

// OfferData представляет данные оффера
type OfferData struct {
	ID             string      `json:"id"`
	UserID         string      `json:"user_id"`
	ScooterID      string      `json:"scooter_id"`
	ZoneID         string      `json:"zone_id"`
	PricePerMinute int         `json:"price_per_minute"`
	PriceUnlock    int         `json:"price_unlock"`
	Deposit        int         `json:"deposit"`
	CreatedAt      time.Time   `json:"created_at"`
	ExpiresAt      time.Time   `json:"expires_at"`
	Status         OfferStatus `json:"status"`
}
