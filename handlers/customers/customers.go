package customers

import (
	"fmt"
	"strings"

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

type Search struct {
	Q      string `json:"q"`
	Status string `json:"status"`
}
type ReasonForm struct {
	Reason string `json:"reason"`
}

func (f *ReasonForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)))
}

type NoteForm struct {
	Note string `json:"note"`
}

func (f *NoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Required, rule.Min(2), rule.Max(2000)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	f, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Customer]().With("user").OrderByDesc("id")
	if q := strings.TrimSpace(f.Q); q != "" {
		id := numeric(q)
		query = query.WhereRaw("(customers.id = ? OR customers.name LIKE ? OR customers.email LIKE ? OR customers.id IN (SELECT customer_id FROM subscriptions WHERE id = ?) OR customers.id IN (SELECT customer_id FROM access_keys WHERE id = ?))", id, "%"+q+"%", "%"+q+"%", id, id)
	}
	if f.Status == "suspended" || f.Status == "active" {
		users := model.Query[models.User]()
		if f.Status == "suspended" {
			users = users.WhereNotNull("suspended_at")
		} else {
			users = users.WhereNull("suspended_at")
		}
		query = query.WhereIn("user_id", users.Select("id"))
	}
	rows, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Customers/Index", inertia.Props{"customers": rows.WithQueryString(), "filters": f, "user": models.CurrentUser(r)})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	c, err = model.Query[models.Customer]().With("user").Find(r, c.ID)
	if err != nil {
		return web.Fail(err)
	}
	subs, err := model.Query[models.Subscription]().WhereEq("customer_id", c.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var subscriptionIDs []int64
	for _, sub := range subs {
		subscriptionIDs = append(subscriptionIDs, sub.ID)
	}
	events, err := model.Query[models.SubscriptionAdminEvent]().WhereIn("subscription_id", subscriptionIDs).OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := model.Query[models.Payment]().WhereEq("customer_id", c.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", c.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var account any
	if c.User != nil {
		account = map[string]any{"id": c.User.ID, "name": c.User.Name, "email": c.User.Email, "suspended_at": c.User.SuspendedAt, "suspension_reason": c.User.SuspensionReason}
	}
	return inertia.Render("Admin/Customers/Show", inertia.Props{"customer": map[string]any{"id": c.ID, "name": c.Name, "email": c.Email, "phone": c.Phone, "notes": c.Notes, "created_at": c.CreatedAt, "user": account}, "subscriptions": subs, "payments": payments, "profiles": profiles, "subscription_events": events, "user": models.CurrentUser(r)})
}

func Suspension(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	if c.UserID == nil {
		return web.Abort(404)
	}
	f, err := r.Validate[ReasonForm]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().Find(r, *c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	actor := models.CurrentUser(r)
	if user.SuspendedAt == nil {
		user.SuspendedAt = &now
		user.SuspensionReason = &f.Reason
		user.SuspendedBy = &actor.ID
	} else {
		user.SuspendedAt = nil
		user.SuspensionReason = nil
		user.SuspendedBy = nil
	}
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}
	status := "suspended"
	if user.SuspendedAt == nil {
		status = "unsuspended"
	}
	if err := actions.RecordAudit(r, &actor.ID, "customer."+status, "customer", c.ID, f.Reason, "user_id="+fmt.Sprint(user.ID)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.customers.show", c.ID)
}

func RevokeSessions(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	if c.UserID == nil {
		return web.Abort(404)
	}
	if _, err := db.Table("sessions").WhereEq("user_id", fmt.Sprint(*c.UserID)).Delete(r); err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().Find(r, *c.UserID)
	if err != nil {
		return web.Fail(err)
	}
	user.RememberToken = nil
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r).ID
	if err := actions.RecordAudit(r, &actor, "customer.sessions_revoked", "customer", c.ID, "", "user_id="+fmt.Sprint(user.ID)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.customers.show", c.ID)
}

func AddNote(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[NoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	entry := fmt.Sprintf("%s · %s (#%d): %s", date.Now(r).Format("2006-01-02 15:04"), models.CurrentUser(r).Name, models.CurrentUser(r).ID, strings.TrimSpace(f.Note))
	if c.Notes != nil && strings.TrimSpace(*c.Notes) != "" {
		entry = *c.Notes + "\n" + entry
	}
	c.Notes = &entry
	if err := model.Save(r, &c); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r).ID
	if err := actions.RecordAudit(r, &actor, "customer.note_added", "customer", c.ID, strings.TrimSpace(f.Note), "internal note"); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.customers.show", c.ID)
}

func Export(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageCustomers()); err != nil {
		return web.Fail(err)
	}
	c, err := model.FromRoute[models.Customer](r)
	if err != nil {
		return web.Fail(err)
	}
	subs, err := model.Query[models.Subscription]().WhereEq("customer_id", c.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := model.Query[models.Payment]().WhereEq("customer_id", c.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", c.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	safeProfiles := make([]map[string]any, 0, len(profiles))
	for _, p := range profiles {
		safeProfiles = append(safeProfiles, map[string]any{"id": p.ID, "name": p.Name, "protocol": p.Protocol, "region_code": p.RegionCode, "status": p.Status, "bytes_used": p.BytesUsed, "created_at": p.CreatedAt, "revoked_at": p.RevokedAt})
	}
	return web.JSON(map[string]any{"customer": map[string]any{"id": c.ID, "name": c.Name, "email": c.Email, "phone": c.Phone, "notes": c.Notes, "created_at": c.CreatedAt}, "subscriptions": subs, "payments": payments, "profiles": safeProfiles})
}

func numeric(s string) any {
	var n int64
	if _, err := fmt.Sscan(s, &n); err != nil {
		return -1
	}
	return n
}
