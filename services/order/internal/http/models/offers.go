package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

type OfferCreateRequest struct {
	ScooterID string `json:"scooter_id" validate:"required"`
	UserID    string `json:"user_id" validate:"required"`
}

func (o *OfferCreateRequest) Validate() error {
	if o.ScooterID == "" {
		return errors.New("scooter_id is required")
	}
	if o.UserID == "" {
		return errors.New("user_id is required")
	}
	if _, err := uuid.Parse(o.ScooterID); err != nil {
		return errors.New("scooter_id must be a valid UUID")
	}
	if _, err := uuid.Parse(o.UserID); err != nil {
		return errors.New("user_id must be a valid UUID")
	}
	return nil
}

type OfferCreateResponse struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	ScooterID      string    `json:"scooter_id"`
	ZoneID         string    `json:"zone_id"`
	PricePerMinute int       `json:"price_per_minute"`
	PriceUnlock    int       `json:"price_unlock"`
	Deposit        int       `json:"deposit"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
}

func (o *OfferCreateResponse) String() (string, error) {
	jsonBytes, err := json.Marshal(o)
	if err != nil {
		return "", fmt.Errorf("marshal offer create response: %w", err)
	}
	return string(jsonBytes), nil
}

func OfferCreateResponseFromModel(offer models.OfferData) OfferCreateResponse {
	return OfferCreateResponse{
		ID:             offer.ID,
		UserID:         offer.UserID,
		ScooterID:      offer.ScooterID,
		ZoneID:         offer.ZoneID,
		PricePerMinute: offer.PricePerMinute,
		PriceUnlock:    offer.PriceUnlock,
		Deposit:        offer.Deposit,
		CreatedAt:      offer.CreatedAt,
		ExpiresAt:      offer.ExpiresAt,
	}
}
