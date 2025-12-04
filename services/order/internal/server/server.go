package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	configClientPkg "github.com/andrey300902/system_design_group_1/services/order/internal/clients/config"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/payment"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/scooters"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/user"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/zone"
	"github.com/andrey300902/system_design_group_1/services/order/internal/config"
	"github.com/andrey300902/system_design_group_1/services/order/internal/http"
	"github.com/andrey300902/system_design_group_1/services/order/internal/http/handlers"
	"github.com/andrey300902/system_design_group_1/services/order/internal/http/middleware"
	"github.com/andrey300902/system_design_group_1/services/order/internal/repository"
	"github.com/andrey300902/system_design_group_1/services/order/internal/services/idempotency"
	offersUsecase "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers"
	ordersUsecase "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/orders"
	"github.com/andrey300902/system_design_group_1/services/order/internal/utils"
)

func newLogger(cfg *config.Config) *zap.Logger {
	var logger *zap.Logger
	var err error
	if cfg.Service.Env == "local" {
		logger, err = zap.NewDevelopment()
	} else {
		logger, err = zap.NewProduction()
	}
	utils.Must(err)
	return logger
}

func newPostgresPool(ctx context.Context, cfg *config.Config) *pgxpool.Pool {
	pool, err := pgxpool.New(ctx, cfg.Postgres.ConnConfig())
	utils.Must(err)
	return pool
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool, logger *zap.Logger) {
	logger.Info("Running database migrations...")

	// Путь к файлу миграций
	migrationPath := "/app/migrations/001_init.sql"

	// Проверяем существование файла
	if _, err := os.Stat(migrationPath); os.IsNotExist(err) {
		// Пробуем альтернативный путь для локальной разработки
		migrationPath = filepath.Join("services", "order", "migrations", "001_init.sql")
		if _, err := os.Stat(migrationPath); os.IsNotExist(err) {
			logger.Warn("Migration file not found, skipping migrations", zap.String("path", migrationPath))
			return
		}
	}

	// Читаем SQL файл
	sqlBytes, err := os.ReadFile(migrationPath)
	if err != nil {
		logger.Error("Failed to read migration file", zap.Error(err))
		return
	}

	// Выполняем миграции
	_, err = pool.Exec(ctx, string(sqlBytes))
	if err != nil {
		logger.Error("Failed to run migrations", zap.Error(err))
		utils.Must(err)
	}

	logger.Info("Database migrations completed successfully")
}

func New(ctx context.Context) {
	cfg := config.NewConfig()

	logger := newLogger(cfg)
	defer func() {
		utils.Must(logger.Sync())
	}()

	logger.Info("Starting server...")

	postgresPool := newPostgresPool(ctx, cfg)

	// Run migrations
	runMigrations(ctx, postgresPool, logger)

	// Repositories
	offersRepository := repository.NewOffersRepository(postgresPool, logger)
	ordersRepository := repository.NewOrders(postgresPool, logger)
	idempotencyRepo := repository.NewIdempotency(postgresPool)

	// Services
	idempotencyService := idempotency.NewService(idempotencyRepo)

	// Clients
	scootersClient := scooters.NewClient(cfg.Scooters.Address)
	zoneClient := zone.NewClient(cfg.Zone.Address)
	userClient := user.NewClient(cfg.User.Address)
	configClient := configClientPkg.NewClient(cfg.Config.Address)
	paymentClient := payment.NewClient(cfg.Payment.Address)

	// Usecases
	offersUsecase := offersUsecase.NewOffersUsecase(offersRepository, scootersClient, zoneClient, userClient, configClient, logger)
	ordersUsecase := ordersUsecase.NewUsecase(offersRepository, ordersRepository, paymentClient)

	// Handlers
	healthHandler := handlers.NewHealthHandler()
	offersHandler := handlers.NewOffersHandler(&offersUsecase, idempotencyService)
	ordersHandler := handlers.NewOrdersHandler(&ordersUsecase, idempotencyService)

	// Echo
	echoService := echo.New()
	echoService.HideBanner = true
	echoService.HidePort = true

	// Prometheus middleware для сбора метрик
	echoService.Use(middleware.PrometheusMiddleware())

	// Prometheus metrics endpoint
	echoService.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	// Router
	http.NewRouter(echoService, healthHandler, offersHandler, ordersHandler)

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Service.Host, cfg.Service.Port)
	logger.Info("Server is listening", zap.String("address", addr))

	if err := echoService.Start(addr); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
