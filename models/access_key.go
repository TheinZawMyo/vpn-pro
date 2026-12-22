package models

import (
	"time"

	"go.laravel.com/model"
)

type AccessKey struct {
	model.Model
	ID             int64      `json:"id"`
	CustomerID     int64      `json:"customer_id"`
	SubscriptionID *int64     `json:"subscription_id"`
	Name           string     `json:"name"`
	OutlineKeyID   string     `json:"outline_key_id"`
	AccessURL      string     `json:"access_url"`
	BytesUsed      int64      `json:"bytes_used" db:",default"`
	RevokedAt      *time.Time `json:"revoked_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Customer       *Customer  `json:"customer,omitzero" model:"belongs_to"`
}
