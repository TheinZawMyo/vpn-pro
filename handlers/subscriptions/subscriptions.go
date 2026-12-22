package subscriptions

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SubscriptionForm struct {
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email" transform:"lowercase"`
	PlanID        int64  `json:"plan_id"`
	Status        string `json:"status"`
}

type SubscriptionStatusForm struct {
	Status string `json:"status"`
}

func (f *SubscriptionStatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("pending", "active", "past_due", "expired", "suspended", "cancelled", "refunded")),
	)
}

func (f *SubscriptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.Required, rule.Max(255)),
		rule.Field(&f.CustomerEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.Status, rule.Required, rule.In("pending", "active", "past_due", "expired", "suspended", "cancelled", "refunded")),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}

	subscriptions, err := model.Query[models.Subscription]().With("customer").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Subscriptions/Index", inertia.Props{
		"subscriptions": subscriptions,
		"user":          models.CurrentUser(r),
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SubscriptionForm]()
	if err != nil {
		return web.Fail(err)
	}

	customer, err := findOrCreateCustomer(r, form)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := activePlan(r, form.PlanID)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	startsAt := now
	current, err := model.Query[models.Subscription]().
		WhereEq("customer_id", customer.ID).
		WhereEq("status", models.SubscriptionActive).
		WhereGt("ends_at", now).
		OrderByDesc("ends_at").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(current) > 0 && current[0].EndsAt != nil {
		startsAt = *current[0].EndsAt
	}
	subscription := models.Subscription{
		CustomerID:      customer.ID,
		Plan:            plan.Name,
		BillingPeriod:   plan.BillingPeriod,
		DurationMonths:  plan.DurationMonths,
		MaxProfiles:     plan.MaxProfiles,
		GracePeriodDays: plan.GracePeriodDays,
		Entitlements:    plan.Entitlements,
		Amount:          plan.Amount,
		Currency:        plan.Currency,
		Status:          models.SubscriptionStatus(form.Status),
		StartsAt:        startsAt,
		EndsAt:          ptr(startsAt.AddDate(0, int(plan.DurationMonths), 0)),
	}
	if err := model.Create(r, &subscription); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.subscriptions.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}

	subscription, err := model.FromRoute[models.Subscription](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SubscriptionStatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !validStatus(form.Status) {
		return web.Invalid("status", "Choose a valid subscription state.")
	}
	if form.Status == string(models.SubscriptionActive) && subscription.Status != models.SubscriptionActive {
		return web.Invalid("status", "Subscriptions are activated only when a payment is approved.")
	}
	subscription.Status = models.SubscriptionStatus(form.Status)
	if subscription.Status == models.SubscriptionCancelled {
		now := date.Now(r)
		subscription.CancelledAt = &now
		subscription.AutoRenew = false
		subscription.CancelAtPeriodEnd = false
	} else if subscription.Status == models.SubscriptionActive {
		subscription.CancelledAt = nil
		subscription.CancelAtPeriodEnd = false
	}
	if err := model.Save(r, &subscription); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.subscriptions.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}

	subscription, err := model.FromRoute[models.Subscription](r)
	if err != nil {
		return web.Fail(err)
	}
	if subscription.Status == models.SubscriptionCancelled {
		return web.RedirectRoute("admin.subscriptions.index")
	}
	subscription.Status = models.SubscriptionCancelled
	subscription.AutoRenew = false
	subscription.CancelAtPeriodEnd = false
	now := date.Now(r)
	subscription.CancelledAt = &now
	if err := model.Save(r, &subscription); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.subscriptions.index")
}

func validStatus(status string) bool {
	switch models.SubscriptionStatus(status) {
	case models.SubscriptionPending, models.SubscriptionActive, models.SubscriptionPastDue,
		models.SubscriptionExpired, models.SubscriptionSuspended, models.SubscriptionCancelled,
		models.SubscriptionRefunded:
		return true
	default:
		return false
	}
}

func findOrCreateCustomer(r *web.Request, form SubscriptionForm) (models.Customer, error) {
	customer, _, err := model.FirstOrCreate[models.Customer](r,
		db.Values{"email": strings.ToLower(strings.TrimSpace(form.CustomerEmail))},
		db.Values{"name": strings.TrimSpace(form.CustomerName)},
	)
	if err != nil {
		return models.Customer{}, fmt.Errorf("save subscription customer: %w", err)
	}
	return customer, nil
}

func activePlan(r *web.Request, id int64) (models.SubscriptionPlan, error) {
	plan, err := model.Query[models.SubscriptionPlan]().WhereEq("is_active", true).Find(r, id)
	if err != nil {
		return models.SubscriptionPlan{}, fmt.Errorf("find active subscription plan: %w", err)
	}
	return plan, nil
}

func ptr(value time.Time) *time.Time {
	return &value
}
