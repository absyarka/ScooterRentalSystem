package models

import "errors"

var (
	ErrIdempotencyKeyAlreadyProcessed = errors.New("idempotency key already processed")
)
