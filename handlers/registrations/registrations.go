package registrations

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	Password        string `json:"password"`
	TermsAccepted   bool   `json:"terms_accepted"`
	PrivacyAccepted bool   `json:"privacy_accepted"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.TermsAccepted, rule.Accepted),
		rule.Field(&f.PrivacyAccepted, rule.Accepted),
	)
}

func Create(r *web.Request) *web.Response {
	if auth.Check(r) {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:                 strings.TrimSpace(form.Name),
		Email:                strings.ToLower(strings.TrimSpace(form.Email)),
		Password:             password,
		Role:                 models.RoleCustomer,
		Locale:               "en",
		NotificationsEnabled: true,
	}
	now := date.Now(r)
	user.TermsAcceptedAt = &now
	user.PrivacyAcceptedAt = &now
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	customer, _, err := model.FirstOrCreate[models.Customer](r,
		db.Values{"email": user.Email},
		db.Values{"name": user.Name},
	)
	if err != nil {
		return web.Fail(err)
	}
	customer.UserID = &user.ID
	if err := model.Save(r, &customer); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("dashboard")
}
