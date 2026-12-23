package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	plans, err := model.Query[models.SubscriptionPlan]().
		WhereEq("is_active", true).
		WhereEq("is_visible", true).
		OrderBy("duration_months").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	locale := r.Session().ValueOr("landing.locale", "en")
	if user := models.CurrentUser(r); user != nil && user.Role == models.RoleCustomer && (user.Locale == "en" || user.Locale == "my") {
		locale = user.Locale
	}
	return inertia.Render("Welcome", inertia.Props{
		"plans":          plans,
		"user":           models.CurrentUser(r),
		"locale":         locale,
		"laravelVersion": laravel.Version,
	})
}

type LocaleForm struct {
	Locale string `json:"locale"`
}

func (f *LocaleForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Locale, rule.Required, rule.In("en", "my")))
}

func SetLocale(r *web.Request) *web.Response {
	f, err := r.Validate[LocaleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); user != nil && user.Role == models.RoleCustomer {
		user.Locale = f.Locale
		if err := model.Save(r, user); err != nil {
			return web.Fail(err)
		}
	}
	r.Session().Put("landing.locale", f.Locale)
	return web.RedirectRoute("home")
}
