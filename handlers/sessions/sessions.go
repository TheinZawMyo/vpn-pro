package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	if auth.Check(r) {
		return redirectHome(r)
	}

	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Email, form.Password, form.Remember, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	return redirectHome(r)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.LogoutCurrentDevice(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}

func redirectHome(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && user.Role == models.RoleCustomer {
		return auth.RedirectIntendedRoute("dashboard")
	}
	return auth.RedirectIntendedRoute("admin.dashboard")
}
