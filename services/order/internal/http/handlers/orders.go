package handlers

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
	internalModels "github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

type OrdersUsecase interface {
	CreateOrder(ctx context.Context, offerID string) (internalModels.OrderData, error)
	FinishOrder(ctx context.Context, orderID string) error
	GetActiveOrderData(ctx context.Context, orderID string) (internalModels.ActiveOrderData, error)
}

type OrdersHandler struct {
	ordersUsecase      OrdersUsecase
	idempotencyHandler IdempotencyHandler
}

func NewOrdersHandler(ordersUsecase OrdersUsecase, idempotencyHandler IdempotencyHandler) OrdersHandler {
	return OrdersHandler{
		ordersUsecase:      ordersUsecase,
		idempotencyHandler: idempotencyHandler,
	}
}

func (h *OrdersHandler) CreateOrderRequest(c echo.Context) error {
	const opName = "CreateOrderRequest"

	orderCreate := new(models.OrderCreateRequest)
	if err := c.Bind(orderCreate); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := orderCreate.Validate(); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	result, err := h.idempotencyHandler.HandleBegin(c.Request().Context(), orderCreate.IdempotencyKey, opName)
	if err != nil {
		return handleError(c, err)
	}
	if result != "" {
		return c.String(http.StatusOK, result)
	}

	order, err := h.ordersUsecase.CreateOrder(c.Request().Context(), orderCreate.OfferID)
	if err != nil {
		return handleError(c, err)
	}

	orderCreateResponse := models.OrderCreateResponseFromModel(order)
	orderCreateResponseString, err := orderCreateResponse.String()
	if err != nil {
		return handleError(c, err)
	}
	if err := h.idempotencyHandler.HandleEnd(
		c.Request().Context(),
		orderCreate.IdempotencyKey,
		opName,
		orderCreateResponseString,
	); err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, orderCreateResponse)
}

func (h *OrdersHandler) FinishOrderRequest(c echo.Context) error {
	const opName = "FinishOrderRequest"

	orderFinish := new(models.OrderFinishRequest)
	if err := c.Bind(orderFinish); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := orderFinish.Validate(); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	result, err := h.idempotencyHandler.HandleBegin(c.Request().Context(), orderFinish.IdempotencyKey, opName)
	if err != nil {
		return handleError(c, err)
	}
	if result != "" {
		return c.String(http.StatusOK, result)
	}

	if finishErr := h.ordersUsecase.FinishOrder(c.Request().Context(), orderFinish.OrderID); finishErr != nil {
		return handleError(c, finishErr)
	}

	orderFinishResponse := models.OrderFinishResponse{OrderID: orderFinish.OrderID}
	orderFinishResponseString, err := orderFinishResponse.String()
	if err != nil {
		return handleError(c, err)
	}
	if err := h.idempotencyHandler.HandleEnd(
		c.Request().Context(),
		orderFinish.IdempotencyKey,
		opName,
		orderFinishResponseString,
	); err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, orderFinishResponse)
}

func (h *OrdersHandler) GetOrderRequest(c echo.Context) error {
	orderID := c.Param("id")
	if orderID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "order_id is required"})
	}

	order, err := h.ordersUsecase.GetActiveOrderData(c.Request().Context(), orderID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(http.StatusOK, models.ActiveOrderResponseFromModel(order))
}
