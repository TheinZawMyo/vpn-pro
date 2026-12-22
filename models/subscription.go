package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Subscription struct {
	model.Model
	ID                         int64                     `json:"id"`
	CustomerID                 int64                     `json:"customer_id"`
	Plan                       string                    `json:"plan"`
	BillingPeriod              BillingPeriod             `json:"billing_period"`
	DurationMonths             int64                     `json:"duration_months"`
	MaxProfiles                int64                     `json:"max_profiles"`
	ProfileLimitOverride       *int64                    `json:"profile_limit_override"`
	ProfileLimitOverrideReason *string                   `json:"profile_limit_override_reason"`
	GracePeriodDays            int64                     `json:"grace_period_days"`
	Entitlements               db.JSON[PlanEntitlements] `json:"entitlements"`
	Amount                     int64                     `json:"amount"`
	Currency                   string                    `json:"currency"`
	Status                     SubscriptionStatus        `json:"status"`
	AutoRenew                  bool                      `json:"auto_renew" db:",default"`
	CancelAtPeriodEnd          bool                      `json:"cancel_at_period_end" db:",default"`
	CancelledAt                *time.Time                `json:"cancelled_at"`
	StartsAt                   time.Time                 `json:"starts_at"`
	EndsAt                     *time.Time                `json:"ends_at"`
	CreatedAt                  time.Time                 `json:"created_at"`
	UpdatedAt                  time.Time                 `json:"updated_at"`
	Customer                   *Customer                 `json:"customer,omitzero" model:"belongs_to"`
}

type SubscriptionStatus string

const (
	SubscriptionPending   SubscriptionStatus = "pending"
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionPastDue   SubscriptionStatus = "past_due"
	SubscriptionExpired   SubscriptionStatus = "expired"
	SubscriptionSuspended SubscriptionStatus = "suspended"
	SubscriptionCancelled SubscriptionStatus = "cancelled"
	SubscriptionRefunded  SubscriptionStatus = "refunded"
)
