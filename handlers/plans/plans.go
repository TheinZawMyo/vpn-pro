package plans

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PlanForm struct {
	Name           string `json:"name"`
	DurationMonths int64  `json:"duration_months"`
	MaxProfiles    int64  `json:"max_profiles"`
	Amount         int64  `json:"amount"`
	IsActive       bool   `json:"is_active"`
}

func (f *PlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.DurationMonths, rule.Required, rule.Min(1), rule.Max(36)),
		rule.Field(&f.MaxProfiles, rule.Required, rule.Min(1), rule.Max(100)),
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
	plan := models.SubscriptionPlan{
		Name:           strings.TrimSpace(form.Name),
		DurationMonths: form.DurationMonths,
		MaxProfiles:    form.MaxProfiles,
		Amount:         form.Amount,
		Currency:       "MMK",
		IsActive:       form.IsActive,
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
	plan, err := model.FromRoute[models.SubscriptionPlan](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PlanForm]()
	if err != nil {
		return web.Fail(err)
	}

	plan.Name = strings.TrimSpace(form.Name)
	plan.DurationMonths = form.DurationMonths
	plan.MaxProfiles = form.MaxProfiles
	plan.Amount = form.Amount
	plan.Currency = "MMK"
	plan.IsActive = form.IsActive
	if err := model.Save(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.plans.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManagePlans()); err != nil {
		return web.Fail(err)
	}
	plan, err := model.FromRoute[models.SubscriptionPlan](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.plans.index")
}
