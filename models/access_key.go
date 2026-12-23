package models

import (
	"time"

	"go.laravel.com/model"
)

type AccessKey struct {
	model.Model
	ID                    int64      `json:"id"`
	CustomerID            int64      `json:"customer_id"`
	SubscriptionID        *int64     `json:"subscription_id"`
	Name                  string     `json:"name"`
	Protocol              string     `json:"protocol"`
	RegionCode            string     `json:"region_code"`
	Status                string     `json:"status"`
	IdempotencyKey        *string    `json:"-"`
	PublicKey             *string    `json:"public_key"`
	AssignedNodeID        *string    `json:"assigned_node_id"`
	OutlineKeyID          string     `json:"-"`
	AccessURL             string     `json:"-"`
	BytesUsed             int64      `json:"bytes_used" db:",default"`
	ProvisionedAt         *time.Time `json:"provisioned_at"`
	LastConfigRetrievedAt *time.Time `json:"last_config_retrieved_at"`
	LastActivityAt        *time.Time `json:"last_activity_at"`
	RevocationRequestedAt *time.Time `json:"revocation_requested_at"`
	RevokedAt             *time.Time `json:"revoked_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	Customer              *Customer  `json:"customer,omitzero" model:"belongs_to"`
}

const (
	ProfilePending   = "pending"
	ProfileActive    = "active"
	ProfileSuspended = "suspended"
	ProfileRevoking  = "revoking"
	ProfileRevoked   = "revoked"
	ProfileFailed    = "failed"
)

type ProfileEvent struct {
	model.Model
	ID          int64     `json:"id"`
	AccessKeyID int64     `json:"access_key_id"`
	ActorUserID *int64    `json:"actor_user_id"`
	Action      string    `json:"action"`
	FromStatus  *string   `json:"from_status"`
	ToStatus    *string   `json:"to_status"`
	Reason      *string   `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}

type ProfileLimitRequest struct {
	model.Model
	ID             int64         `json:"id"`
	CustomerID     int64         `json:"customer_id"`
	SubscriptionID int64         `json:"subscription_id"`
	RequestedLimit int64         `json:"requested_limit"`
	Reason         string        `json:"reason"`
	Status         string        `json:"status"`
	ReviewedBy     *int64        `json:"reviewed_by"`
	ReviewedAt     *time.Time    `json:"reviewed_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	Customer       *Customer     `json:"customer,omitzero" model:"belongs_to"`
	Subscription   *Subscription `json:"subscription,omitzero" model:"belongs_to"`
}
