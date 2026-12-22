package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type SubscriptionPlan struct {
	model.Model
	ID              int64                     `json:"id"`
	Name            string                    `json:"name"`
	Description     string                    `json:"description"`
	BillingPeriod   BillingPeriod             `json:"billing_period"`
	DurationMonths  int64                     `json:"duration_months"`
	MaxProfiles     int64                     `json:"max_profiles"`
	GracePeriodDays int64                     `json:"grace_period_days"`
	Entitlements    db.JSON[PlanEntitlements] `json:"entitlements"`
	Amount          int64                     `json:"amount"`
	Currency        string                    `json:"currency"`
	IsActive        bool                      `json:"is_active"`
	IsVisible       bool                      `json:"is_visible"`
	EffectiveAt     *time.Time                `json:"effective_at"`
	Version         int64                     `json:"version"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
}

type BillingPeriod string

const (
	BillingMonthly    BillingPeriod = "monthly"
	BillingQuarterly  BillingPeriod = "quarterly"
	BillingSemiannual BillingPeriod = "semiannual"
	BillingAnnual     BillingPeriod = "annual"
)

func (period BillingPeriod) DurationMonths() (int64, bool) {
	switch period {
	case BillingMonthly:
		return 1, true
	case BillingQuarterly:
		return 3, true
	case BillingSemiannual:
		return 6, true
	case BillingAnnual:
		return 12, true
	default:
		return 0, false
	}
}

type PlanEntitlements struct {
	AllowedProtocols   []string `json:"allowed_protocols"`
	AllowedRegions     []string `json:"allowed_regions"`
	TrafficQuotaBytes  int64    `json:"traffic_quota_bytes"`
	TrafficResetPeriod string   `json:"traffic_reset_period"`
	FairUsePolicy      string   `json:"fair_use_policy"`
	SupportTier        string   `json:"support_tier"`
	ResellerEligible   bool     `json:"reseller_eligible"`
	ConcurrencyLimit   int64    `json:"concurrency_limit"`
}

func DefaultPlanEntitlements() PlanEntitlements {
	return PlanEntitlements{
		AllowedProtocols:   []string{"outline"},
		AllowedRegions:     []string{"*"},
		TrafficResetPeriod: "none",
		SupportTier:        "standard",
	}
}
