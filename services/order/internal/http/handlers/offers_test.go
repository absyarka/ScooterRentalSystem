package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
	internalModels "github.com/andrey300902/system_design_group_1/services/order/internal/models"
	usecases "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers"
	offersModels "github.com/andrey300902/system_design_group_1/services/order/internal/usecases/offers/models"
)

type mockOffersUsecase struct {
	createOfferFunc func(ctx context.Context, req offersModels.OfferCreateRequest) (internalModels.OfferData, error)
}

func (m *mockOffersUsecase) CreateOffer(ctx context.Context, req offersModels.OfferCreateRequest) (internalModels.OfferData, error) {
	if m.createOfferFunc != nil {
		return m.createOfferFunc(ctx, req)
	}
	return internalModels.OfferData{}, nil
}

var _ usecases.OffersUsecaseInterface = (*mockOffersUsecase)(nil)

type mockIdempotencyHandler struct {
	handleBeginFunc func(ctx context.Context, key string, operation string) (string, error)
	handleEndFunc   func(ctx context.Context, key string, operation string, result string) error
}

func (m *mockIdempotencyHandler) HandleBegin(ctx context.Context, key string, operation string) (string, error) {
	if m.handleBeginFunc != nil {
		return m.handleBeginFunc(ctx, key, operation)
	}
	return "", nil
}

func (m *mockIdempotencyHandler) HandleEnd(ctx context.Context, key string, operation string, result string) error {
	if m.handleEndFunc != nil {
		return m.handleEndFunc(ctx, key, operation, result)
	}
	return nil
}

var _ IdempotencyHandler = (*mockIdempotencyHandler)(nil)

func TestOffersHandler_CreateOfferRequest_Success(t *testing.T) {
	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()
	offerID := uuid.New()
	zoneID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{
		createOfferFunc: func(_ context.Context, _ offersModels.OfferCreateRequest) (internalModels.OfferData, error) {
			return internalModels.OfferData{
				ID:             offerID.String(),
				UserID:         userID.String(),
				ScooterID:      scooterID.String(),
				ZoneID:         zoneID.String(),
				PricePerMinute: 200,
				PriceUnlock:    0,
				Deposit:        1000,
			}, nil
		},
	}

	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	err := handler.CreateOfferRequest(c)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d. Body: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response models.OfferCreateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.ID != offerID.String() {
		t.Errorf("Expected offer ID %s, got %s", offerID.String(), response.ID)
	}

	if response.UserID != userID.String() {
		t.Errorf("Expected user ID %s, got %s", userID.String(), response.UserID)
	}

	if response.ScooterID != scooterID.String() {
		t.Errorf("Expected scooter ID %s, got %s", scooterID.String(), response.ScooterID)
	}

	if response.PricePerMinute != 200 {
		t.Errorf("Expected price per minute 200, got %d", response.PricePerMinute)
	}
}

func TestOffersHandler_CreateOfferRequest_InvalidJSON(t *testing.T) {
	e := echo.New()

	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader([]byte("invalid json")))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{}
	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	_ = handler.CreateOfferRequest(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestOffersHandler_CreateOfferRequest_MissingScooterID(t *testing.T) {
	e := echo.New()

	userID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: "",
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{}
	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	_ = handler.CreateOfferRequest(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for missing scooter_id, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestOffersHandler_CreateOfferRequest_MissingUserID(t *testing.T) {
	e := echo.New()

	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    "",
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{}
	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	_ = handler.CreateOfferRequest(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for missing user_id, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestOffersHandler_CreateOfferRequest_InvalidUUID(t *testing.T) {
	e := echo.New()

	requestBody := models.OfferCreateRequest{
		UserID:    "invalid-uuid",
		ScooterID: "invalid-uuid",
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{
		createOfferFunc: func(_ context.Context, _ offersModels.OfferCreateRequest) (internalModels.OfferData, error) {
			return internalModels.OfferData{
				ID:             uuid.New().String(),
				UserID:         "invalid-uuid",
				ScooterID:      "invalid-uuid",
				ZoneID:         uuid.New().String(),
				PricePerMinute: 200,
				PriceUnlock:    0,
				Deposit:        1000,
			}, nil
		},
	}
	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	_ = handler.CreateOfferRequest(c)

	// UUID validation is now enabled, invalid UUIDs should return 400
	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for invalid UUID, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestOffersHandler_CreateOfferRequest_UsecaseError(t *testing.T) {
	e := echo.New()

	userID := uuid.New()
	scooterID := uuid.New()

	requestBody := models.OfferCreateRequest{
		UserID:    userID.String(),
		ScooterID: scooterID.String(),
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/offers", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	mockUsecase := &mockOffersUsecase{
		createOfferFunc: func(_ context.Context, _ offersModels.OfferCreateRequest) (internalModels.OfferData, error) {
			return internalModels.OfferData{}, errors.New("usecase error")
		},
	}

	mockIdempotency := &mockIdempotencyHandler{}
	handler := NewOffersHandler(mockUsecase, mockIdempotency)

	// Act
	_ = handler.CreateOfferRequest(c)

	// Assert
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d for usecase error, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestOffersHandler_CreateOfferRequest_EmptyBody(t *testing.T) {
	t.Skip("TODO: Тест для пустого тела запроса")
}

func TestOffersHandler_CreateOfferRequest_ExtraFields(t *testing.T) {
	t.Skip("TODO: Тест для запроса с дополнительными полями")
}
