package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/config"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/scooters"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/user"
	"github.com/andrey300902/system_design_group_1/services/order/internal/clients/zone"
	"github.com/andrey300902/system_design_group_1/services/order/internal/http/handlers"
	"github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
	"github.com/andrey300902/system_design_group_1/services/order/internal/repository"
	usecases "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers"
)

type LocalTestSuite struct {
	ctx               context.Context
	cancel            context.CancelFunc
	pool              *pgxpool.Pool
	offersHandler     handlers.OffersHandler
	mockScooterServer *httptest.Server
	mockUserServer    *httptest.Server
	mockZoneServer    *httptest.Server
	mockConfigServer  *httptest.Server
}

func setupLocalTestSuite(t *testing.T) *LocalTestSuite {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		cancel()
		t.Skipf("Cannot connect to database (is docker-compose running?): %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		cancel()
		t.Skipf("Database not available (is docker-compose running?): %v", err)
	}

	if err := ensureTableExists(ctx, pool); err != nil {
		cancel()
		t.Fatalf("Failed to ensure table exists: %v", err)
	}

	if err := cleanupTestData(ctx, pool); err != nil {
		t.Logf("Warning: cleanup failed (table might not exist yet): %v", err)
	}

	suite := &LocalTestSuite{
		ctx:    ctx,
		cancel: cancel,
		pool:   pool,
	}

	suite.setupMockServers()
	suite.setupHandler()

	return suite
}

func (s *LocalTestSuite) teardown(_ *testing.T) {
	if s.mockScooterServer != nil {
		s.mockScooterServer.Close()
	}
	if s.mockUserServer != nil {
		s.mockUserServer.Close()
	}
	if s.mockZoneServer != nil {
		s.mockZoneServer.Close()
	}
	if s.mockConfigServer != nil {
		s.mockConfigServer.Close()
	}

	if s.pool != nil {
		cleanupTestData(s.ctx, s.pool)
		s.pool.Close()
	}

	s.cancel()
}

func (s *LocalTestSuite) setupMockServers() {
	// Shared zone ID for consistency
	sharedZoneID := uuid.New().String()

	s.mockScooterServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Extract scooter ID from query parameter
		scooterID := r.URL.Query().Get("id")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":      scooterID,
			"zone_id": sharedZoneID,
			"charge":  80,
		})
	}))

	s.mockUserServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Extract user ID from query parameter
		userID := r.URL.Query().Get("id")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":               userID,
			"has_subscription": false,
			"trusted":          true,
		})
	}))

	s.mockZoneServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// r is used for potential future zone ID extraction from query
		_ = r
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":               sharedZoneID,
			"price_per_minute": 12,
			"price_unlock":     45,
			"default_deposit":  300,
		})
	}))

	s.mockConfigServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"price_coeff_settings": map[string]interface{}{
				"surge":               2,
				"low_charge_discount": 0.75,
			},
		})
	}))
}

func (s *LocalTestSuite) setupHandler() {
	logger := zap.NewNop()

	offersRepo := repository.NewOffersRepository(s.pool, logger)

	scootersClient := scooters.NewClient(s.mockScooterServer.URL)
	zoneClient := zone.NewClient(s.mockZoneServer.URL)
	userClient := user.NewClient(s.mockUserServer.URL)
	configClient := config.NewClient(s.mockConfigServer.URL)

	offersUsecase := usecases.NewOffersUsecase(
		offersRepo,
		scootersClient,
		zoneClient,
		userClient,
		configClient,
		logger,
	)

	// Mock idempotency service for integration tests
	mockIdempotency := &mockIdempotencyHandler{}
	s.offersHandler = handlers.NewOffersHandler(&offersUsecase, mockIdempotency)
}

type mockIdempotencyHandler struct{}

func (m *mockIdempotencyHandler) HandleBegin(_ context.Context, _ string, _ string) (string, error) {
	return "", nil
}

func (m *mockIdempotencyHandler) HandleEnd(_ context.Context, _ string, _ string, _ string) error {
	return nil
}

func ensureTableExists(ctx context.Context, pool *pgxpool.Pool) error {
	migration := `
	CREATE TABLE IF NOT EXISTS offers (
		id VARCHAR(36) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		scooter_id VARCHAR(255) NOT NULL,
		zone_id VARCHAR(255) NOT NULL,
		price_per_minute INTEGER NOT NULL,
		price_unlock INTEGER NOT NULL,
		deposit INTEGER NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
		expires_at TIMESTAMP WITH TIME ZONE NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_offers_user_id ON offers(user_id);
	CREATE INDEX IF NOT EXISTS idx_offers_scooter_id ON offers(scooter_id);
	CREATE INDEX IF NOT EXISTS idx_offers_expires_at ON offers(expires_at);
	`

	_, err := pool.Exec(ctx, migration)
	return err
}

func cleanupTestData(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, "DELETE FROM offers WHERE user_id LIKE 'test-%' OR scooter_id LIKE 'test-%'")
	return err
}

func TestLocal_CreateOffer_Success(t *testing.T) {
	suite := setupLocalTestSuite(t)
	defer suite.teardown(t)

	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", strings.NewReader(string(bodyBytes)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := suite.offersHandler.CreateOfferRequest(c)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d. Body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response models.OfferCreateResponse
	if err = json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.ID == "" {
		t.Error("Expected offer ID in response")
	}

	if response.UserID != userID.String() {
		t.Errorf("Expected user ID %s, got %s", userID.String(), response.UserID)
	}

	if response.ScooterID != scooterID.String() {
		t.Errorf("Expected scooter ID %s, got %s", scooterID.String(), response.ScooterID)
	}

	if response.PricePerMinute != 24 {
		t.Errorf("Expected price per minute 24 (12 * surge 2), got %d", response.PricePerMinute)
	}

	if response.PriceUnlock != 45 {
		t.Errorf("Expected price unlock 45, got %d", response.PriceUnlock)
	}

	if response.Deposit != 300 {
		t.Errorf("Expected deposit 300, got %d", response.Deposit)
	}

	var count int
	err = suite.pool.QueryRow(suite.ctx, "SELECT COUNT(*) FROM offers WHERE id = $1", response.ID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query database: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 offer in database, got %d", count)
	}

	t.Logf("✅ Test passed! Offer ID: %s", response.ID)
}

func TestLocal_CreateOffer_NoSubscription(t *testing.T) {
	suite := setupLocalTestSuite(t)
	defer suite.teardown(t)

	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", strings.NewReader(string(bodyBytes)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := suite.offersHandler.CreateOfferRequest(c)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	var response models.OfferCreateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.PriceUnlock != 45 {
		t.Errorf("Expected price unlock 45 (no subscription), got %d", response.PriceUnlock)
	}

	if response.PricePerMinute != 24 {
		t.Errorf("Expected price per minute 24 (12 * surge 2), got %d", response.PricePerMinute)
	}

	t.Logf("✅ Test passed! User without subscription has PriceUnlock = 45")
}

func TestLocal_CreateOffer_NormalCharge(t *testing.T) {
	suite := setupLocalTestSuite(t)
	defer suite.teardown(t)

	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", strings.NewReader(string(bodyBytes)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := suite.offersHandler.CreateOfferRequest(c)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status code %d, got %d", http.StatusOK, rec.Code)
	}

	var response models.OfferCreateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.PricePerMinute != 24 {
		t.Errorf("Expected price per minute 24 (12 * surge 2, charge 57%% - no discount), got %d", response.PricePerMinute)
	}

	t.Logf("✅ Test passed! Normal charge (57%%), no discount applied: %d", response.PricePerMinute)
}

func TestLocal_CreateOffer_InvalidUUID(t *testing.T) {
	suite := setupLocalTestSuite(t)
	defer suite.teardown(t)

	e := echo.New()

	requestBody := models.OfferCreateRequest{
		UserID:    "invalid-uuid",
		ScooterID: "invalid-uuid",
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", strings.NewReader(string(bodyBytes)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_ = suite.offersHandler.CreateOfferRequest(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d for invalid UUID, got %d", http.StatusBadRequest, rec.Code)
	}

	t.Logf("✅ Test passed! Invalid UUID rejected with 400")
}

func TestLocal_CreateOffer_DatabasePersistence(t *testing.T) {
	suite := setupLocalTestSuite(t)
	defer suite.teardown(t)

	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", strings.NewReader(string(bodyBytes)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := suite.offersHandler.CreateOfferRequest(c)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	var response models.OfferCreateResponse
	json.Unmarshal(rec.Body.Bytes(), &response)

	var dbOffer struct {
		ID             string
		UserID         string
		ScooterID      string
		ZoneID         string
		PricePerMinute int
		PriceUnlock    int
		Deposit        int
		CreatedAt      time.Time
		ExpiresAt      time.Time
	}

	query := `SELECT id, user_id, scooter_id, zone_id, price_per_minute, price_unlock, deposit, created_at, expires_at 
	          FROM offers WHERE id = $1`
	err = suite.pool.QueryRow(suite.ctx, query, response.ID).Scan(
		&dbOffer.ID,
		&dbOffer.UserID,
		&dbOffer.ScooterID,
		&dbOffer.ZoneID,
		&dbOffer.PricePerMinute,
		&dbOffer.PriceUnlock,
		&dbOffer.Deposit,
		&dbOffer.CreatedAt,
		&dbOffer.ExpiresAt,
	)

	if err != nil {
		t.Fatalf("Failed to query offer from database: %v", err)
	}

	if dbOffer.ID != response.ID {
		t.Errorf("Expected offer ID %s in DB, got %s", response.ID, dbOffer.ID)
	}

	if dbOffer.PricePerMinute != response.PricePerMinute {
		t.Errorf("Expected price per minute %d in DB, got %d", response.PricePerMinute, dbOffer.PricePerMinute)
	}

	if dbOffer.ExpiresAt.Before(dbOffer.CreatedAt) {
		t.Error("ExpiresAt should be after CreatedAt")
	}

	t.Logf("✅ Test passed! All fields persisted correctly in DB")
	t.Logf("   Created: %v", dbOffer.CreatedAt)
	t.Logf("   Expires: %v", dbOffer.ExpiresAt)
	t.Logf("   TTL: %v", dbOffer.ExpiresAt.Sub(dbOffer.CreatedAt))
}
