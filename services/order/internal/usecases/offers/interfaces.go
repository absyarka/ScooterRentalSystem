package usecases

import (
	"context"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
	offersModels "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers/models"
)

type OffersUsecaseInterface interface {
	CreateOffer(ctx context.Context, req offersModels.OfferCreateRequest) (models.OfferData, error)
}
