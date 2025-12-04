package repository

import (
	"context"
	"fmt"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Orders struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewOrders(pool *pgxpool.Pool, logger *zap.Logger) Orders {
	return Orders{
		pool:   pool,
		logger: logger,
	}
}

const saveOrderDataQuery = `
INSERT INTO orders (id, offer_id, start_time, finish_time, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
`

func (r Orders) SaveOrderData(ctx context.Context, order models.OrderData) error {
	_, err := r.pool.Exec(ctx, saveOrderDataQuery,
		order.ID,
		order.OfferID,
		order.StartTime,
		order.FinishTime,
		order.CreatedAt,
		order.UpdatedAt,
	)
	return err
}

const getOrderDataQuery = `
SELECT 
	"or"."id", 
	"or".offer_id, 
	"or".start_time, 
	"or".finish_time, 
	"or".created_at, 
	"or".updated_at, 

	"of".user_id, 
	"of".scooter_id, 
	"of".zone_id, 
	"of".price_per_minute, 
	"of".price_unlock, 
	"of".deposit, 
	"of".created_at, 
	"of".expires_at
FROM orders "or"
LEFT JOIN offers "of" ON "or".offer_id = "of"."id"
WHERE "or"."id" = $1
`

func (r Orders) GetOrderData(ctx context.Context, id string) (models.OrderData, error) {
	var order models.OrderData
	err := r.pool.QueryRow(ctx, getOrderDataQuery, id).Scan(
		&order.ID,
		&order.OfferID,
		&order.StartTime,
		&order.FinishTime,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.UserID,
		&order.ScooterID,
		&order.ZoneID,
		&order.PricePerMinute,
		&order.PriceUnlock,
		&order.Deposit,
		&order.OfferCreatedAt,
		&order.OfferExpiresAt,
	)
	if err != nil {
		return models.OrderData{}, fmt.Errorf("scan order data: %w", err)
	}

	order.OfferStatus = models.OfferStatusTaken

	if order.FinishTime != nil {
		if order.FinishTime.Sub(order.StartTime) < models.CancelThreshold {
			order.Status = models.OrderStatusCanceled
		} else {
			order.Status = models.OrderStatusFinished
		}
	} else {
		order.Status = models.OrderStatusActive
	}

	return order, nil
}

const updateOrderDataQuery = `
UPDATE orders
SET finish_time = $1
WHERE id = $2
`

func (r Orders) UpdateOrderData(ctx context.Context, order models.OrderData) error {
	_, err := r.pool.Exec(ctx, updateOrderDataQuery, order.FinishTime, order.ID)
	return err
}
