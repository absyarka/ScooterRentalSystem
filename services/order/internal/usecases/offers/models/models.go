package models

import (
	"github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
)

type OfferCreateRequest struct {
	ScooterID string `json:"scooter_id"`
	UserID    string `json:"user_id"`
}

func (o *OfferCreateRequest) FromRequest(request *models.OfferCreateRequest) error {
	o.ScooterID = request.ScooterID
	o.UserID = request.UserID
	return nil
}
