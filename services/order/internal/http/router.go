package http

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/andrey300902/system_design_group_1/services/order/internal/http/handlers"
	customMiddleware "github.com/andrey300902/system_design_group_1/services/order/internal/http/middleware"
)

func NewRouter(
	e *echo.Echo,
	healthHandler handlers.HealthHandler,
	offersHandler handlers.OffersHandler,
	ordersHandler handlers.OrdersHandler,
) {
	e.Use(middleware.Logger(), middleware.Recover(), customMiddleware.PrometheusMiddleware())

	// Health check
	e.GET("/health", healthHandler.HealthCheck)

	// Metrics endpoint
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	// API v1 group
	v1 := e.Group("/api/v1")

	// Offers API
	v1.POST("/offers", offersHandler.CreateOfferRequest)

	// Orders API
	v1.POST("/orders", ordersHandler.CreateOrderRequest)
	v1.GET("/orders/:id", ordersHandler.GetOrderRequest)
	v1.PUT("/orders/:id/finish", ordersHandler.FinishOrderRequest)
}
