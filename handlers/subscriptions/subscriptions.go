package subscriptions

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/actions"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Filters struct {
	Status   string `json:"status"`
	Plan     string `json:"plan"`
	Customer string `json:"customer"`
	From     string `json:"from"`
	To       string `json:"to"`
	Reseller string `json:"reseller"`
}
type ActionForm struct {
	Action       string `json:"action"`
	Reason       string `json:"reason"`
	ExtendDays   int64  `json:"extend_days"`
	ProfileLimit int64  `json:"profile_limit"`
}

func (f *ActionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Action, rule.Required, rule.In("extend", "suspend", "resume", "cancel", "expire", "set_profile_limit", "clear_profile_limit")), rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)), rule.Field(&f.ExtendDays, rule.Min(0), rule.Max(3650)), rule.Field(&f.ProfileLimit, rule.Min(0), rule.Max(100)))
}

type ManualForm struct {
	CustomerID int64  `json:"customer_id"`
	PlanID     int64  `json:"plan_id"`
	Reason     string `json:"reason"`
}

func (f *ManualForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CustomerID, rule.Required, rule.Min(1)), rule.Field(&f.PlanID, rule.Required, rule.Min(1)), rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)))
}

type BulkForm struct {
	IDs    string `json:"ids"`
	Action string `json:"action"`
	Reason string `json:"reason"`
}

func (f *BulkForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Max(300)), rule.Field(&f.Action, rule.Required, rule.In("suspend", "cancel")), rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Subscription]().With("customer").OrderByDesc("id")
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Plan != "" {
		q = q.WhereLike("plan", "%"+f.Plan+"%", false)
	}
	if f.Customer != "" {
		customers := model.Query[models.Customer]().WhereRaw("(customers.id = ? OR customers.email LIKE ? OR customers.name LIKE ?)", toInt(f.Customer), "%"+f.Customer+"%", "%"+f.Customer+"%")
		q = q.WhereIn("customer_id", customers.Select("id"))
	}
	if f.From != "" {
		if t, e := time.Parse("2006-01-02", f.From); e == nil {
			q = q.WhereGe("starts_at", t)
		}
	}
	if f.To != "" {
		if t, e := time.Parse("2006-01-02", f.To); e == nil {
			q = q.WhereLe("starts_at", t.Add(24*time.Hour))
		}
	}
	if f.Reseller != "" {
		q = q.WhereEq("customer_id", toInt(f.Reseller))
	}
	subs, err := q.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	customers, err := model.Query[models.Customer]().OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	plans, err := model.Query[models.SubscriptionPlan]().WhereEq("is_active", true).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	events, err := model.Query[models.SubscriptionAdminEvent]().OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Subscriptions/Index", inertia.Props{"subscriptions": subs.WithQueryString(), "customers": customers, "plans": plans, "events": events, "filters": f, "can_create_manual": models.CurrentUser(r).Role == models.RolePlatformOwner || models.CurrentUser(r).Role == models.RoleSuperAdmin, "user": models.CurrentUser(r)})
}

func Manual(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RolePlatformOwner && user.Role != models.RoleSuperAdmin {
		return web.Abort(403)
	}
	f, err := r.Validate[ManualForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := model.Query[models.Customer]().Find(r, f.CustomerID)
	if err != nil {
		return web.Fail(err)
	}
	p, err := model.Query[models.SubscriptionPlan]().WhereEq("is_active", true).Find(r, f.PlanID)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	sub := models.Subscription{CustomerID: c.ID, Plan: p.Name, BillingPeriod: p.BillingPeriod, DurationMonths: p.DurationMonths, MaxProfiles: p.MaxProfiles, GracePeriodDays: p.GracePeriodDays, Entitlements: p.Entitlements, Amount: p.Amount, Currency: "MMK", Status: models.SubscriptionActive, StartsAt: now, EndsAt: ptr(now.AddDate(0, int(p.DurationMonths), 0))}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &sub); err != nil {
			return err
		}
		return audit(ctx, user.ID, sub, "manual_comped", f.Reason, fmt.Sprintf("plan=%d; starts=%s; ends=%s", p.ID, sub.StartsAt.Format(time.RFC3339), sub.EndsAt.Format(time.RFC3339)))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.subscriptions.index")
}

func Action(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	s, err := model.FromRoute[models.Subscription](r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[ActionForm]()
	if err != nil {
		return web.Fail(err)
	}
	before := fmt.Sprintf("status=%s; ends=%v; profile_override=%v", s.Status, s.EndsAt, s.ProfileLimitOverride)
	switch f.Action {
	case "extend":
		if f.ExtendDays < 1 {
			return web.Invalid("extend_days", "Enter at least one day.")
		}
		start := date.Now(r)
		if s.EndsAt != nil && s.EndsAt.After(start) {
			start = *s.EndsAt
		}
		end := start.AddDate(0, 0, int(f.ExtendDays))
		s.EndsAt = &end
	case "suspend":
		if s.Status != models.SubscriptionActive {
			return web.Invalid("action", "Only active subscriptions can be suspended.")
		}
		s.Status = models.SubscriptionSuspended
	case "resume":
		if s.Status != models.SubscriptionSuspended {
			return web.Invalid("action", "Only suspended subscriptions can be resumed.")
		}
		s.Status = models.SubscriptionActive
	case "cancel":
		s.Status = models.SubscriptionCancelled
		s.AutoRenew = false
		s.CancelAtPeriodEnd = false
		now := date.Now(r)
		s.CancelledAt = &now
	case "expire":
		s.Status = models.SubscriptionExpired
		s.AutoRenew = false
	case "set_profile_limit":
		if f.ProfileLimit < 1 {
			return web.Invalid("profile_limit", "Limit must be between 1 and 100.")
		}
		v := f.ProfileLimit
		s.ProfileLimitOverride = &v
		reason := strings.TrimSpace(f.Reason)
		s.ProfileLimitOverrideReason = &reason
	case "clear_profile_limit":
		s.ProfileLimitOverride = nil
		s.ProfileLimitOverrideReason = nil
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &s); err != nil {
			return err
		}
		return audit(ctx, models.CurrentUser(r).ID, s, f.Action, f.Reason, before+fmt.Sprintf(" -> status=%s; ends=%v; profile_override=%v", s.Status, s.EndsAt, s.ProfileLimitOverride))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.subscriptions.index")
}

func Bulk(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSubscriptions()); err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[BulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	parts := strings.Split(f.IDs, ",")
	if len(parts) == 0 || len(parts) > 50 {
		return web.Invalid("ids", "Select between 1 and 50 subscriptions.")
	}
	seen := map[int64]bool{}
	actor := models.CurrentUser(r)
	selected := make([]models.Subscription, 0, len(parts))
	for _, part := range parts {
		id, e := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if e != nil || id < 1 || seen[id] {
			return web.Invalid("ids", "Subscription IDs must be unique positive numbers.")
		}
		seen[id] = true
		s, e := model.Query[models.Subscription]().Find(r, id)
		if e != nil {
			return web.Fail(e)
		}
		if f.Action == "suspend" {
			if s.Status != models.SubscriptionActive {
				return web.Invalid("ids", "Every selected subscription must be active to suspend.")
			}
		}
		selected = append(selected, s)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, s := range selected {
			before := string(s.Status)
			if f.Action == "suspend" {
				s.Status = models.SubscriptionSuspended
			} else {
				s.Status = models.SubscriptionCancelled
				s.AutoRenew = false
				s.CancelAtPeriodEnd = false
				now := date.Now(ctx)
				s.CancelledAt = &now
			}
			if err := model.Save(ctx, &s); err != nil {
				return err
			}
			event := models.SubscriptionAdminEvent{SubscriptionID: s.ID, ActorUserID: &actor.ID, Action: "bulk_" + f.Action, Reason: f.Reason, Details: before + " -> " + string(s.Status)}
			if err := model.Create(ctx, &event); err != nil {
				return err
			}
			if err := actions.RecordAudit(ctx, &actor.ID, "bulk_"+f.Action, "subscription", s.ID, f.Reason, before+" -> "+string(s.Status)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.subscriptions.index")
}

func Destroy(r *web.Request) *web.Response { return Action(r) }
func audit(ctx context.Context, actorID int64, s models.Subscription, action, reason, details string) error {
	e := models.SubscriptionAdminEvent{SubscriptionID: s.ID, ActorUserID: &actorID, Action: action, Reason: strings.TrimSpace(reason), Details: details}
	if err := model.Create(ctx, &e); err != nil {
		return err
	}
	return actions.RecordAudit(ctx, &actorID, action, "subscription", s.ID, strings.TrimSpace(reason), details)
}
func ptr(t time.Time) *time.Time { return &t }
func toInt(v string) int64       { n, _ := strconv.ParseInt(v, 10, 64); return n }
