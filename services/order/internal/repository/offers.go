package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

type OffersRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewOffersRepository(pool *pgxpool.Pool, logger *zap.Logger) OffersRepository {
	return OffersRepository{
		pool:   pool,
		logger: logger,
	}
}

const saveOfferDataQuery = `
INSERT INTO offers (id, user_id, scooter_id, zone_id, price_per_minute, price_unlock, deposit, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
`

func (r OffersRepository) SaveOfferData(ctx context.Context, offer models.OfferData) error {
	_, err := r.pool.Exec(ctx, saveOfferDataQuery,
		offer.ID,
		offer.UserID,
		offer.ScooterID,
		offer.ZoneID,
		offer.PricePerMinute,
		offer.PriceUnlock,
		offer.Deposit,
		offer.CreatedAt,
		offer.ExpiresAt,
	)

	return err
}

const getOfferDataQuery = `
SELECT off."id", off."user_id", off."scooter_id", off."zone_id", off."price_per_minute", off."price_unlock", off."deposit", off."created_at", off."expires_at", ord."id"
FROM offers off
LEFT JOIN orders ord ON off."id" = ord."offer_id"
WHERE off."id" = $1
`

func (r OffersRepository) GetOfferData(ctx context.Context, id string) (models.OfferData, error) {
	var offer models.OfferData
	var orderID *uuid.UUID
	err := r.pool.QueryRow(ctx, getOfferDataQuery, id).Scan(
		&offer.ID,
		&offer.UserID,
		&offer.ScooterID,
		&offer.ZoneID,
		&offer.PricePerMinute,
		&offer.PriceUnlock,
		&offer.Deposit,
		&offer.CreatedAt,
		&offer.ExpiresAt,
		&orderID,
	)
	if err != nil {
		return models.OfferData{}, fmt.Errorf("scan offer data: %w", err)
	}

	if orderID != nil {
		offer.Status = models.OfferStatusTaken
	} else if time.Now().After(offer.ExpiresAt) {
		offer.Status = models.OfferStatusExpired
	} else {
		offer.Status = models.OfferStatusActive
	}

	return offer, nil
}
