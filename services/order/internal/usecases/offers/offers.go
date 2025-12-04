package usecases

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/config"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/scooters"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/user"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/zone"
	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
	offersModels "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers/models"
)

type Repository interface {
	SaveOfferData(ctx context.Context, offer models.OfferData) error
}

var _ OffersUsecaseInterface = (*OffersUsecase)(nil)

type OffersUsecase struct {
	offersRepository Repository
	scootersClient   *scooters.Client
	zoneClient       *zone.Client
	userClient       *user.Client
	configClient     *config.Client
	logger           *zap.Logger
}

func NewOffersUsecase(
	offersRepository Repository,
	scootersClient *scooters.Client,
	zoneClient *zone.Client,
	userClient *user.Client,
	configClient *config.Client,
	logger *zap.Logger,
) OffersUsecase {
	return OffersUsecase{
		offersRepository: offersRepository,
		scootersClient:   scootersClient,
		zoneClient:       zoneClient,
		userClient:       userClient,
		configClient:     configClient,
		logger:           logger,
	}
}

func (u OffersUsecase) CreateOffer(ctx context.Context, req offersModels.OfferCreateRequest) (models.OfferData, error) {
	scooterData, err := u.scootersClient.GetScooterData(ctx, req.ScooterID)
	if err != nil {
		return models.OfferData{}, err
	}

	tariff, err := u.zoneClient.GetTariffZone(ctx, scooterData.ZoneID)
	if err != nil {
		return models.OfferData{}, err
	}

	userProfile, err := u.userClient.GetUserProfile(ctx, req.UserID)
	if err != nil {
		return models.OfferData{}, err
	}

	configs, err := u.configClient.GetConfigs(ctx)
	if err != nil {
		return models.OfferData{}, err
	}

	actualPricePerMinute := tariff.PricePerMinute
	if configs.PriceCoeffSettings.Surge > 0 && configs.PriceCoeffSettings.LowChargeDiscount > 0 {
		actualPricePerMinute = int(float64(tariff.PricePerMinute) * float64(configs.PriceCoeffSettings.Surge))
		if scooterData.Charge < models.LowChargeDiscountThreshold {
			actualPricePerMinute = int(float64(actualPricePerMinute) * float64(configs.PriceCoeffSettings.LowChargeDiscount))
		}
	}

	actualPriceUnlock := tariff.PriceUnlock
	if userProfile.HasSubscription {
		actualPriceUnlock = 0
	}

	offer := models.OfferData{
		ID:             uuid.New().String(),
		UserID:         userProfile.ID,
		ScooterID:      scooterData.ID,
		ZoneID:         scooterData.ZoneID,
		PricePerMinute: actualPricePerMinute,
		PriceUnlock:    actualPriceUnlock,
		Deposit:        tariff.DefaultDeposit,
		CreatedAt:      time.Now(),
		ExpiresAt:      time.Now().Add(models.OfferExpirationTime),
	}

	if err := u.offersRepository.SaveOfferData(ctx, offer); err != nil {
		return models.OfferData{}, err
	}

	return offer, nil
}
