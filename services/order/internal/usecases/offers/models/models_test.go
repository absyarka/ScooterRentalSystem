package models

import (
	"testing"

	"github.com/google/uuid"

	httpModels "github.com/andrey300902/system_design_group_1/services/order/internal/http/models"
)

func TestOfferCreateRequest_FromRequest_Success(t *testing.T) {
	userID := uuid.New().String()
	scooterID := uuid.New().String()

	httpReq := &httpModels.OfferCreateRequest{
		UserID:    userID,
		ScooterID: scooterID,
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if req.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, req.UserID)
	}

	if req.ScooterID != scooterID {
		t.Errorf("Expected ScooterID %s, got %s", scooterID, req.ScooterID)
	}
}

func TestOfferCreateRequest_FromRequest_InvalidScooterID(t *testing.T) {
	userID := uuid.New().String()

	httpReq := &httpModels.OfferCreateRequest{
		UserID:    userID,
		ScooterID: "invalid-uuid",
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	// Since FromRequest doesn't validate UUID format, this should not error
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if req.ScooterID != "invalid-uuid" {
		t.Errorf("Expected ScooterID 'invalid-uuid', got %s", req.ScooterID)
	}
}

func TestOfferCreateRequest_FromRequest_InvalidUserID(t *testing.T) {
	scooterID := uuid.New().String()

	httpReq := &httpModels.OfferCreateRequest{
		UserID:    "invalid-uuid",
		ScooterID: scooterID,
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	// Since FromRequest doesn't validate UUID format, this should not error
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if req.UserID != "invalid-uuid" {
		t.Errorf("Expected UserID 'invalid-uuid', got %s", req.UserID)
	}
}

func TestOfferCreateRequest_FromRequest_EmptyScooterID(t *testing.T) {
	userID := uuid.New().String()

	httpReq := &httpModels.OfferCreateRequest{
		UserID:    userID,
		ScooterID: "",
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	// FromRequest doesn't validate empty values
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if req.ScooterID != "" {
		t.Errorf("Expected empty ScooterID, got %s", req.ScooterID)
	}
}

func TestOfferCreateRequest_FromRequest_EmptyUserID(t *testing.T) {
	scooterID := uuid.New().String()

	httpReq := &httpModels.OfferCreateRequest{
		UserID:    "",
		ScooterID: scooterID,
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	// FromRequest doesn't validate empty values
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if req.UserID != "" {
		t.Errorf("Expected empty UserID, got %s", req.UserID)
	}
}

func TestOfferCreateRequest_FromRequest_BothInvalid(t *testing.T) {
	httpReq := &httpModels.OfferCreateRequest{
		UserID:    "invalid-uuid",
		ScooterID: "invalid-uuid",
	}

	var req OfferCreateRequest
	err := req.FromRequest(httpReq)

	// FromRequest doesn't validate UUID format
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if req.UserID != "invalid-uuid" || req.ScooterID != "invalid-uuid" {
		t.Error("Expected both IDs to be 'invalid-uuid'")
	}
}

func TestOfferCreateRequest_FromRequest_NilRequest(t *testing.T) {
	var req OfferCreateRequest

	// Это вызовет panic, но в реальном коде такого не должно быть
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for nil request")
		}
	}()

	_ = req.FromRequest(nil)
}

func TestOfferCreateRequest_FromRequest_ValidFormats(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		scooterID string
		wantError bool
	}{
		{
			name:      "Standard UUID format",
			userID:    "550e8400-e29b-41d4-a716-446655440000",
			scooterID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			wantError: false,
		},
		{
			name:      "UUID without hyphens",
			userID:    "550e8400e29b41d4a716446655440000",
			scooterID: "6ba7b8109dad11d180b400c04fd430c8",
			wantError: false,
		},
		{
			name:      "Mixed case UUID",
			userID:    "550E8400-E29B-41D4-A716-446655440000",
			scooterID: "6BA7B810-9DAD-11D1-80B4-00C04FD430C8",
			wantError: false,
		},
		{
			name:      "Invalid length",
			userID:    "550e8400-e29b-41d4-a716",
			scooterID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			wantError: false, // FromRequest doesn't validate UUID format
		},
		{
			name:      "Invalid characters",
			userID:    "550e8400-e29b-41d4-a716-44665544000g",
			scooterID: "6ba7b810-9dad-11d1-80b4-00c04fd430c8",
			wantError: false, // FromRequest doesn't validate UUID format
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpReq := &httpModels.OfferCreateRequest{
				UserID:    tt.userID,
				ScooterID: tt.scooterID,
			}

			var req OfferCreateRequest
			err := req.FromRequest(httpReq)

			if (err != nil) != tt.wantError {
				t.Errorf("FromRequest() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}
