package models

import (
	"time"

	"go.laravel.com/model"
)

type PaymentProviderEvent struct {
	model.Model
	ID          int64      `json:"id"`
	Provider    string     `json:"provider"`
	EventID     string     `json:"event_id"`
	EventType   string     `json:"event_type"`
	PaymentID   *int64     `json:"payment_id"`
	Status      string     `json:"status"`
	PayloadHash string     `json:"payload_hash"`
	ReceivedAt  time.Time  `json:"received_at"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

const (
	ProviderEventProcessed = "processed"
	ProviderEventDuplicate = "duplicate"
	ProviderEventRejected  = "rejected"
)
