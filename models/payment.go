package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Payment struct {
	model.Model
	ID                   int64                     `json:"id"`
	CustomerID           int64                     `json:"customer_id"`
	PlanID               int64                     `json:"plan_id"`
	PlanName             string                    `json:"plan_name"`
	BillingPeriod        BillingPeriod             `json:"billing_period"`
	DurationMonths       int64                     `json:"duration_months"`
	MaxProfiles          int64                     `json:"max_profiles"`
	GracePeriodDays      int64                     `json:"grace_period_days"`
	Entitlements         db.JSON[PlanEntitlements] `json:"entitlements"`
	SubscriptionID       *int64                    `json:"subscription_id"`
	Amount               int64                     `json:"amount"`
	Currency             string                    `json:"currency"`
	Method               string                    `json:"method"`
	TransactionReference string                    `json:"transaction_reference"`
	CustomerNote         *string                   `json:"customer_note"`
	Status               string                    `json:"status"`
	Provider             string                    `json:"provider"`
	MerchantReference    *string                   `json:"merchant_reference"`
	ProviderPaymentID    *string                   `json:"provider_payment_id"`
	PaidAt               *time.Time                `json:"paid_at"`
	FailureReason        *string                   `json:"failure_reason"`
	ReviewReason         *string                   `json:"review_reason"`
	RefundStatus         *string                   `json:"refund_status"`
	RefundRequestReason  *string                   `json:"refund_request_reason"`
	RefundRequestedAt    *time.Time                `json:"refund_requested_at"`
	RefundReviewReason   *string                   `json:"refund_review_reason"`
	RefundReviewedBy     *int64                    `json:"refund_reviewed_by"`
	RefundReviewedAt     *time.Time                `json:"refund_reviewed_at"`
	ReviewedBy           *int64                    `json:"reviewed_by"`
	ReviewedAt           *time.Time                `json:"reviewed_at"`
	IdempotencyKey       string                    `json:"-"`
	CreatedAt            time.Time                 `json:"created_at"`
	UpdatedAt            time.Time                 `json:"updated_at"`
	Customer             *Customer                 `json:"customer,omitzero" model:"belongs_to"`
	Plan                 *SubscriptionPlan         `json:"plan,omitzero" model:"belongs_to"`
}

const (
	PaymentInitiated         = "initiated"
	PaymentPending           = "pending"
	PaymentPaid              = "paid"
	PaymentFailed            = "failed"
	PaymentRefunded          = "refunded"
	PaymentPartiallyRefunded = "partially_refunded"
	PaymentDisputed          = "disputed"
)
