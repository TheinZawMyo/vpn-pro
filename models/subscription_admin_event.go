package models

import (
	"go.laravel.com/model"
	"time"
)

type SubscriptionAdminEvent struct {
	model.Model
	ID             int64     `json:"id"`
	SubscriptionID int64     `json:"subscription_id"`
	ActorUserID    *int64    `json:"actor_user_id"`
	Action         string    `json:"action"`
	Reason         string    `json:"reason"`
	Details        string    `json:"details"`
	CreatedAt      time.Time `json:"created_at"`
}
