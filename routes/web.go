package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/customer"
	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/plans"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/subscriptions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store).Name("login.store")
	route.Get("/register", registrations.Create).Name("register")
	route.Post("/register", registrations.Store).Name("register.store")
	route.Post("/logout", sessions.Destroy).Middleware(auth.Authenticate{}).Name("logout")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-reset"))
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword).Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-reset"))
	})

	route.Get("/dashboard", customer.Dashboard).Middleware(auth.Authenticate{}).Name("dashboard")
	route.Get("/account/settings", account.Edit).Middleware(auth.Authenticate{}).Name("account.edit")
	route.Put("/account/settings", account.Update).Middleware(auth.Authenticate{}).Name("account.update")
	route.Get("/account/export", account.Export).Middleware(auth.Authenticate{}).Name("account.export")
	route.Post("/account/deletion-request", account.RequestDeletion).Middleware(auth.Authenticate{}).Name("account.deletion-request")
	route.Post("/account/sessions/logout-others", account.LogoutOtherDevices).Middleware(auth.Authenticate{}).Name("account.sessions.logout-others")

	admin := route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{})
	admin.Get("/", dashboard.Show).Name("dashboard")
	admin.Get("/subscriptions", subscriptions.Index).Name("subscriptions.index")
	admin.Post("/subscriptions", subscriptions.Store).Name("subscriptions.store")
	admin.Put("/subscriptions/{subscription}", subscriptions.Update).Name("subscriptions.update")
	admin.Delete("/subscriptions/{subscription}", subscriptions.Destroy).Name("subscriptions.destroy")
	admin.Get("/plans", plans.Index).Name("plans.index")
	admin.Post("/plans", plans.Store).Name("plans.store")
	admin.Put("/plans/{plan}", plans.Update).Name("plans.update")
	admin.Delete("/plans/{plan}", plans.Destroy).Name("plans.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
