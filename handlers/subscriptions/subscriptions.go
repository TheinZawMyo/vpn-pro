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

func (f *SubscriptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.Required, rule.Max(255)),
		rule.Field(&f.CustomerEmail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.Status, rule.Required, rule.In("active", "expired", "cancelled")),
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
	plans, err := model.Query[models.SubscriptionPlan]().WhereEq("is_active", true).OrderBy("duration_months").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Subscriptions/Index", inertia.Props{
		"subscriptions": subscriptions,
		"plans":         plans,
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
	subscription := models.Subscription{
		CustomerID:     customer.ID,
		Plan:           plan.Name,
		DurationMonths: plan.DurationMonths,
		MaxProfiles:    plan.MaxProfiles,
		Amount:         plan.Amount,
		Currency:       plan.Currency,
		Status:         form.Status,
		StartsAt:       now,
		EndsAt:         ptr(now.AddDate(0, int(plan.DurationMonths), 0)),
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

	subscription.CustomerID = customer.ID
	subscription.Plan = plan.Name
	subscription.DurationMonths = plan.DurationMonths
	subscription.MaxProfiles = plan.MaxProfiles
	subscription.Amount = plan.Amount
	subscription.Currency = plan.Currency
	subscription.Status = form.Status
	subscription.EndsAt = ptr(subscription.StartsAt.AddDate(0, int(plan.DurationMonths), 0))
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
	if err := model.Delete(r, &subscription); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.subscriptions.index")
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
