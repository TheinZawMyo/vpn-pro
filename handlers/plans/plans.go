package plans

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PlanForm struct {
	Name               string `json:"name"`
	Description        string `json:"description"`
	BillingPeriod      string `json:"billing_period"`
	MaxProfiles        int64  `json:"max_profiles"`
	GracePeriodDays    int64  `json:"grace_period_days"`
	AllowedProtocols   string `json:"allowed_protocols"`
	AllowedRegions     string `json:"allowed_regions"`
	TrafficQuotaGB     int64  `json:"traffic_quota_gb"`
	TrafficResetPeriod string `json:"traffic_reset_period"`
	FairUsePolicy      string `json:"fair_use_policy"`
	SupportTier        string `json:"support_tier"`
	ResellerEligible   bool   `json:"reseller_eligible"`
	Amount             int64  `json:"amount"`
	IsActive           bool   `json:"is_active"`
	IsVisible          bool   `json:"is_visible"`
}

func (f *PlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.BillingPeriod, rule.Required, rule.In("monthly", "quarterly", "semiannual", "annual")),
		rule.Field(&f.MaxProfiles, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.GracePeriodDays, rule.Required, rule.Min(0), rule.Max(30)),
		rule.Field(&f.AllowedProtocols, rule.Required, rule.Max(120)),
		rule.Field(&f.AllowedRegions, rule.Required, rule.Max(120)),
		rule.Field(&f.TrafficQuotaGB, rule.Required, rule.Min(0), rule.Max(1000000)),
		rule.Field(&f.TrafficResetPeriod, rule.Required, rule.In("none", "monthly", "quarterly", "annual")),
		rule.Field(&f.FairUsePolicy, rule.Max(2000)),
		rule.Field(&f.SupportTier, rule.Required, rule.In("standard", "priority")),
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePlans()); err != nil {
		return web.Fail(err)
	}

	plans, err := model.Query[models.SubscriptionPlan]().OrderBy("duration_months").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plans/Index", inertia.Props{
		"plans": plans,
		"user":  models.CurrentUser(r),
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePlans()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	period := models.BillingPeriod(form.BillingPeriod)
	durationMonths, _ := period.DurationMonths()
	entitlements, invalidField := form.entitlements()
	if invalidField != "" {
		return web.Invalid(invalidField, "Choose supported values separated by commas.")
	}
	plan := models.SubscriptionPlan{
		Name:            strings.TrimSpace(form.Name),
		BillingPeriod:   period,
		DurationMonths:  durationMonths,
		MaxProfiles:     form.MaxProfiles,
		GracePeriodDays: form.GracePeriodDays,
		Entitlements:    entitlements,
		Amount:          form.Amount,
		Currency:        "MMK",
		IsActive:        form.IsActive,
		Description:     strings.TrimSpace(form.Description),
		IsVisible:       form.IsVisible,
		EffectiveAt:     timePtr(time.Now()),
		Version:         1,
	}
	if err := model.Create(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.plans.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePlans()); err != nil {
		return web.Fail(err)
	}
	plan, err := model.FromRoute[models.SubscriptionPlan](r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	period := models.BillingPeriod(form.BillingPeriod)
	durationMonths, _ := period.DurationMonths()
	entitlements, invalidField := form.entitlements()
	if invalidField != "" {
		return web.Invalid(invalidField, "Choose supported values separated by commas.")
	}

	plan.Name = strings.TrimSpace(form.Name)
	plan.Description = strings.TrimSpace(form.Description)
	plan.BillingPeriod = period
	plan.DurationMonths = durationMonths
	plan.MaxProfiles = form.MaxProfiles
	plan.GracePeriodDays = form.GracePeriodDays
	plan.Entitlements = entitlements
	plan.Amount = form.Amount
	plan.Currency = "MMK"
	plan.IsActive = form.IsActive
	plan.IsVisible = form.IsVisible
	plan.EffectiveAt = timePtr(time.Now())
	plan.Version++
	if err := model.Save(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.plans.index")
}

func (f *PlanForm) entitlements() (db.JSON[models.PlanEntitlements], string) {
	protocols, err := listValues(f.AllowedProtocols, map[string]bool{"outline": true, "wireguard": true, "openvpn": true})
	if err != nil {
		return db.JSON[models.PlanEntitlements]{}, "allowed_protocols"
	}
	regions, err := listValues(f.AllowedRegions, map[string]bool{"*": true, "SG": true, "JP": true, "TH": true, "US": true})
	if err != nil {
		return db.JSON[models.PlanEntitlements]{}, "allowed_regions"
	}
	reset := f.TrafficResetPeriod
	if f.TrafficQuotaGB == 0 {
		reset = "none"
	}
	return db.JSON[models.PlanEntitlements]{V: models.PlanEntitlements{
		AllowedProtocols:   protocols,
		AllowedRegions:     regions,
		TrafficQuotaBytes:  f.TrafficQuotaGB * 1_000_000_000,
		TrafficResetPeriod: reset,
		FairUsePolicy:      strings.TrimSpace(f.FairUsePolicy),
		SupportTier:        f.SupportTier,
		ResellerEligible:   f.ResellerEligible,
		ConcurrencyLimit:   0,
	}}, ""
}

func listValues(raw string, allowed map[string]bool) ([]string, error) {
	values := strings.Split(raw, ",")
	seen := make(map[string]bool, len(values))
	clean := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || !allowed[value] || seen[value] {
			return nil, fmt.Errorf("invalid list value")
		}
		seen[value] = true
		clean = append(clean, value)
	}
	return clean, nil
}

func timePtr(value time.Time) *time.Time { return &value }

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePlans()); err != nil {
		return web.Fail(err)
	}
	plan, err := model.FromRoute[models.SubscriptionPlan](r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.plans.index")
}
