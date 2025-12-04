package models

import (
	"testing"

	"github.com/google/uuid"

	"github.com/andrey300902/system_design_group_1/services/order/internal/models"
)

func TestOfferCreateRequest_Validate_Success(t *testing.T) {
	req := OfferCreateRequest{
		ScooterID: uuid.New().String(),
		UserID:    uuid.New().String(),
	}

	err := req.Validate()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestOfferCreateRequest_Validate_MissingScooterID(t *testing.T) {
	req := OfferCreateRequest{
		ScooterID: "",
		UserID:    uuid.New().String(),
	}

	err := req.Validate()
	if err == nil {
		t.Error("Expected validation error for missing scooter_id")
	}

	expectedError := "scooter_id is required"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestOfferCreateRequest_Validate_MissingUserID(t *testing.T) {
	req := OfferCreateRequest{
		ScooterID: uuid.New().String(),
		UserID:    "",
	}

	err := req.Validate()
	if err == nil {
		t.Error("Expected validation error for missing user_id")
	}

	expectedError := "user_id is required"
	if err.Error() != expectedError {
		t.Errorf("Expected error message '%s', got '%s'", expectedError, err.Error())
	}
}

func TestOfferCreateRequest_Validate_BothFieldsMissing(t *testing.T) {
	req := OfferCreateRequest{
		ScooterID: "",
		UserID:    "",
	}

	err := req.Validate()
	if err == nil {
		t.Error("Expected validation error for missing fields")
	}
}

func TestOfferCreateResponseFromModel_Success(t *testing.T) {
	offerID := uuid.New().String()
	userID := uuid.New().String()
	scooterID := uuid.New().String()
	zoneID := uuid.New().String()

	offerData := models.OfferData{
		ID:             offerID,
		UserID:         userID,
		ScooterID:      scooterID,
		ZoneID:         zoneID,
		PricePerMinute: 100,
		PriceUnlock:    50,
		Deposit:        1000,
	}

	response := OfferCreateResponseFromModel(offerData)

	if response.ID != offerID {
		t.Errorf("Expected ID %s, got %s", offerID, response.ID)
	}

	if response.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, response.UserID)
	}

	if response.ScooterID != scooterID {
		t.Errorf("Expected ScooterID %s, got %s", scooterID, response.ScooterID)
	}

	if response.ZoneID != zoneID {
		t.Errorf("Expected ZoneID %s, got %s", zoneID, response.ZoneID)
	}

	if response.PricePerMinute != 100 {
		t.Errorf("Expected PricePerMinute 100, got %d", response.PricePerMinute)
	}

	if response.PriceUnlock != 50 {
		t.Errorf("Expected PriceUnlock 50, got %d", response.PriceUnlock)
	}

	if response.Deposit != 1000 {
		t.Errorf("Expected Deposit 1000, got %d", response.Deposit)
	}
}

func TestOfferCreateResponseFromModel_ZeroValues(t *testing.T) {
	offerData := models.OfferData{
		ID:             uuid.New().String(),
		UserID:         uuid.New().String(),
		ScooterID:      uuid.New().String(),
		ZoneID:         uuid.New().String(),
		PricePerMinute: 0,
		PriceUnlock:    0,
		Deposit:        0,
	}

	response := OfferCreateResponseFromModel(offerData)

	if response.PricePerMinute != 0 {
		t.Errorf("Expected PricePerMinute 0, got %d", response.PricePerMinute)
	}

	if response.PriceUnlock != 0 {
		t.Errorf("Expected PriceUnlock 0, got %d", response.PriceUnlock)
	}

	if response.Deposit != 0 {
		t.Errorf("Expected Deposit 0, got %d", response.Deposit)
	}
}

func TestOfferCreateRequest_Validate_WhitespaceValues(t *testing.T) {
	tests := []struct {
		name      string
		scooterID string
		userID    string
		wantError bool
	}{
		{
			name:      "Whitespace scooter ID",
			scooterID: "   ",
			userID:    uuid.New().String(),
			wantError: true, // UUID validation должна отклонить whitespace
		},
		{
			name:      "Whitespace user ID",
			scooterID: uuid.New().String(),
			userID:    "   ",
			wantError: true, // UUID validation должна отклонить whitespace
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := OfferCreateRequest{
				ScooterID: tt.scooterID,
				UserID:    tt.userID,
			}

			err := req.Validate()
			if (err != nil) != tt.wantError {
				t.Errorf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}
