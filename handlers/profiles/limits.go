package profiles

import (
	"context"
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

type LimitRequestForm struct {
	RequestedLimit int64  `json:"requested_limit"`
	Reason         string `json:"reason"`
}

func (f *LimitRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RequestedLimit, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)),
	)
}

type ReviewLimitRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (f *ReviewLimitRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("approved", "rejected")),
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
	)
}

func RequestLimit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[LimitRequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	subscriptions, err := model.Query[models.Subscription]().WhereEq("customer_id", customer.ID).WhereEq("status", models.SubscriptionActive).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	current := subscriptionForLimit(subscriptions, date.Now(r))
	if current == nil {
		return web.Invalid("subscription", "An active subscription is required to request more profile slots.")
	}
	currentLimit := current.MaxProfiles
	if current.ProfileLimitOverride != nil {
		currentLimit = *current.ProfileLimitOverride
	}
	if form.RequestedLimit <= currentLimit {
		return web.Invalid("requested_limit", "Enter a limit greater than your current allowance.")
	}
	existing, err := model.Query[models.ProfileLimitRequest]().WhereEq("customer_id", customer.ID).WhereEq("status", "pending").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(existing) > 0 {
		return web.Invalid("requested_limit", "You already have a profile limit request awaiting review.")
	}
	request := models.ProfileLimitRequest{
		CustomerID:     customer.ID,
		SubscriptionID: current.ID,
		RequestedLimit: form.RequestedLimit,
		Reason:         strings.TrimSpace(form.Reason),
		Status:         "pending",
	}
	if err := model.Create(r, &request); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Your profile limit request was sent for review.")
	return web.RedirectRoute("dashboard")
}

type LimitRequestFilters struct {
	Status string `json:"status"`
}

func LimitRequests(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[LimitRequestFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.ProfileLimitRequest]().With("customer", "subscription")
	if filters.Status == "pending" || filters.Status == "approved" || filters.Status == "rejected" {
		query = query.WhereEq("status", filters.Status)
	}
	requests, err := query.OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/ProfileLimitRequests/Index", inertia.Props{"requests": requests.WithQueryString(), "filters": filters, "user": models.CurrentUser(r)})
}

func ReviewLimit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProfiles()); err != nil {
		return web.Fail(err)
	}
	request, err := model.FromRoute[models.ProfileLimitRequest](r, "request")
	if err != nil {
		return web.Fail(err)
	}
	if request.Status != "pending" {
		return web.Invalid("status", "This request has already been reviewed.")
	}
	form, err := r.Validate[ReviewLimitRequest]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.Status == "approved" {
			subscription, err := model.Query[models.Subscription]().WhereEq("id", request.SubscriptionID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			limit := request.RequestedLimit
			subscription.ProfileLimitOverride = &limit
			reason := strings.TrimSpace(form.Reason)
			subscription.ProfileLimitOverrideReason = &reason
			if err := model.Save(ctx, &subscription); err != nil {
				return err
			}
		}
		request.Status = form.Status
		request.Reason = strings.TrimSpace(request.Reason + "\nReview: " + form.Reason)
		reviewedBy := models.CurrentUser(ctx).ID
		now := date.Now(ctx)
		request.ReviewedBy = &reviewedBy
		request.ReviewedAt = &now
		return model.Save(ctx, &request)
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Profile limit request reviewed.")
	return web.RedirectRoute("admin.profile-limit-requests.index")
}

func subscriptionForLimit(subscriptions []models.Subscription, now time.Time) *models.Subscription {
	for i := range subscriptions {
		candidate := &subscriptions[i]
		if candidate.StartsAt.After(now) || candidate.EndsAt != nil && candidate.EndsAt.Before(now.AddDate(0, 0, -int(candidate.GracePeriodDays))) {
			continue
		}
		return candidate
	}
	return nil
}
