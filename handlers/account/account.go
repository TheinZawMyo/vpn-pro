package account

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Preferences struct {
	Name                 string `json:"name"`
	Locale               string `json:"locale"`
	NotificationsEnabled bool   `json:"notifications_enabled"`
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

type LocalePreference struct {
	Locale string `json:"locale"`
}

func (f *LocalePreference) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Locale, rule.Required, rule.In("en", "my")))
}

func SetLocale(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	f, err := r.Validate[LocalePreference]()
	if err != nil {
		return web.Fail(err)
	}
	user.Locale = f.Locale
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("dashboard")
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func (f *Preferences) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Locale, rule.Required, rule.In("en", "my")),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	return inertia.Render("Customer/Settings", inertia.Props{"user": user})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[Preferences]()
	if err != nil {
		return web.Fail(err)
	}
	user.Name = strings.TrimSpace(form.Name)
	user.Locale = form.Locale
	user.NotificationsEnabled = form.NotificationsEnabled
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Your account preferences were saved.")
	return web.RedirectRoute("account.edit")
}

func Export(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	subscriptions, err := model.Query[models.Subscription]().WhereEq("customer_id", customer.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := model.Query[models.AccessKey]().WhereEq("customer_id", customer.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	profileData := make([]map[string]any, 0, len(profiles))
	for _, profile := range profiles {
		profileData = append(profileData, map[string]any{
			"id": profile.ID, "name": profile.Name, "bytes_used": profile.BytesUsed,
			"created_at": profile.CreatedAt, "revoked_at": profile.RevokedAt,
		})
	}
	return web.JSON(map[string]any{
		"account": map[string]any{
			"name": user.Name, "email": user.Email, "role": user.Role,
			"email_verified_at": user.EmailVerifiedAt, "locale": user.Locale,
			"notifications_enabled": user.NotificationsEnabled,
			"terms_accepted_at":     user.TermsAcceptedAt, "privacy_accepted_at": user.PrivacyAcceptedAt,
			"created_at": user.CreatedAt,
		},
		"customer": map[string]any{
			"name": customer.Name, "email": customer.Email, "phone": customer.Phone,
			"created_at": customer.CreatedAt,
		},
		"subscriptions": subscriptions,
		"profiles":      profileData,
	}).WithHeader("Cache-Control", "no-store")
}

func RequestDeletion(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if user.AccountDeletionRequestedAt == nil {
		now := date.Now(r)
		user.AccountDeletionRequestedAt = &now
		if err := model.Save(r, user); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", "Your account deletion request has been recorded. Support will contact you to confirm the next steps.")
	return web.RedirectRoute("account.edit")
}

func LogoutOtherDevices(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "You have been signed out on your other devices.")
	return web.RedirectRoute("account.edit")
}
