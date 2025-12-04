package orders

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/payment"
	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

type OffersRepository interface {
	GetOfferData(ctx context.Context, id string) (models.OfferData, error)
}

type Repository interface {
	SaveOrderData(ctx context.Context, order models.OrderData) error
	GetOrderData(ctx context.Context, id string) (models.OrderData, error)
	UpdateOrderData(ctx context.Context, order models.OrderData) error
}

type Usecase struct {
	offersRepository OffersRepository
	ordersRepository Repository
	paymentClient    *payment.Client
}

func NewUsecase(offersRepository OffersRepository, ordersRepository Repository, paymentClient *payment.Client) Usecase {
	return Usecase{offersRepository: offersRepository, ordersRepository: ordersRepository, paymentClient: paymentClient}
}

func (u *Usecase) CreateOrder(ctx context.Context, offerID string) (models.OrderData, error) {
	offer, err := u.offersRepository.GetOfferData(ctx, offerID)
	if err != nil {
		return models.OrderData{}, fmt.Errorf("get offer data: %w", err)
	}

	if offer.Status == models.OfferStatusTaken {
		return models.OrderData{}, models.ErrOfferAlreadyTaken
	}

	if offer.Status == models.OfferStatusExpired {
		return models.OrderData{}, models.ErrOfferExpired
	}

	order := models.OrderData{
		ID:        uuid.New().String(),
		OfferID:   offer.ID,
		StartTime: time.Now(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Status:    models.OrderStatusActive,
	}
	if err := u.paymentClient.HoldMoneyForOrder(offer.UserID, order.ID, offer.Deposit); err != nil {
		return models.OrderData{}, fmt.Errorf("hold money for order: %w", err)
	}

	if err := u.ordersRepository.SaveOrderData(ctx, order); err != nil {
		return models.OrderData{}, fmt.Errorf("save order data: %w", err)
	}

	return order, nil
}

func (u *Usecase) FinishOrder(ctx context.Context, orderID string) error {
	order, err := u.ordersRepository.GetOrderData(ctx, orderID)
	if err != nil {
		return fmt.Errorf("get order data: %w", err)
	}

	if order.Status != models.OrderStatusActive {
		return models.ErrOrderNotActive
	}

	finishTime := time.Now()
	order.FinishTime = &finishTime

	if err := u.ordersRepository.UpdateOrderData(ctx, order); err != nil {
		return fmt.Errorf("update order data: %w", err)
	}

	if time.Since(order.StartTime) < models.CancelThreshold {
		if err := u.paymentClient.ClearMoneyForOrder(order.UserID, orderID, 0); err != nil {
			return fmt.Errorf("clear money for order: %w", err)
		}
		return nil
	}

	if err := u.paymentClient.ClearMoneyForOrder(order.UserID, orderID, int(order.CalculateCurrentPrice())); err != nil {
		return fmt.Errorf("clear money for order: %w", err)
	}

	return nil
}

func (u *Usecase) GetActiveOrderData(ctx context.Context, orderID string) (models.ActiveOrderData, error) {
	order, err := u.ordersRepository.GetOrderData(ctx, orderID)
	if err != nil {
		return models.ActiveOrderData{}, fmt.Errorf("get order data: %w", err)
	}

	if order.Status != models.OrderStatusActive {
		return models.ActiveOrderData{}, models.ErrOrderAlreadyFinished
	}

	return models.ActiveOrderData{
		ID:             order.ID,
		StartTime:      order.StartTime,
		ScooterID:      order.ScooterID,
		ZoneID:         order.ZoneID,
		PricePerMinute: order.PricePerMinute,
		PriceUnlock:    order.PriceUnlock,
		Deposit:        order.Deposit,
		CurrentPrice:   order.CalculateCurrentPrice(),
	}, nil
}
