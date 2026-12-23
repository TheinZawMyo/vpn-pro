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
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/nodes"
	"app/handlers/passwords"
	"app/handlers/payments"
	"app/handlers/plans"
	"app/handlers/profiles"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/subscriptions"
	"app/handlers/support"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Post("/locale", welcome.SetLocale).Name("locale.set")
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
	route.Get("/support", support.CustomerIndex).Middleware(auth.Authenticate{}).Name("support.index")
	route.Post("/support", support.CustomerStore).Middleware(auth.Authenticate{}).Name("support.store")
	route.Post("/support/{ticket}/messages", support.CustomerReply).Middleware(auth.Authenticate{}).Name("support.messages.store")
	route.Get("/dashboard/guide", customer.Guide).Middleware(auth.Authenticate{}).Name("dashboard.guide")
	route.Post("/dashboard/subscription/cancellation", customer.CancelSubscription).Middleware(auth.Authenticate{}).Name("dashboard.subscription.cancel")
	route.Post("/dashboard/profiles", profiles.Store).Middleware(auth.Authenticate{}).Name("dashboard.profiles.store")
	route.Patch("/dashboard/profiles/{profile}", profiles.Rename).Middleware(auth.Authenticate{}).Name("dashboard.profiles.update")
	route.Delete("/dashboard/profiles/{profile}", profiles.Revoke).Middleware(auth.Authenticate{}).Name("dashboard.profiles.destroy")
	route.Get("/dashboard/profiles/{profile}/config", profiles.Config).Middleware(auth.Authenticate{}).Name("dashboard.profiles.config")
	route.Post("/dashboard/profile-limit-requests", profiles.RequestLimit).Middleware(auth.Authenticate{}).Name("dashboard.profile-limit-requests.store")
	route.Post("/payments", payments.Submit).Middleware(auth.Authenticate{}).Name("payments.store")
	route.Post("/payments/provider", payments.Checkout).Middleware(auth.Authenticate{}).Name("payments.provider")
	route.Get("/payments/{payment}/receipt", payments.Receipt).Middleware(auth.Authenticate{}).Name("payments.receipt")
	route.Post("/payments/{payment}/refund", payments.RefundRequest).Middleware(auth.Authenticate{}).Name("payments.refund.store")
	route.Get("/account/settings", account.Edit).Middleware(auth.Authenticate{}).Name("account.edit")
	route.Put("/account/settings", account.Update).Middleware(auth.Authenticate{}).Name("account.update")
	route.Post("/account/locale", account.SetLocale).Middleware(auth.Authenticate{}).Name("account.locale")
	route.Get("/account/export", account.Export).Middleware(auth.Authenticate{}).Name("account.export")
	route.Post("/account/deletion-request", account.RequestDeletion).Middleware(auth.Authenticate{}).Name("account.deletion-request")
	route.Post("/account/sessions/logout-others", account.LogoutOtherDevices).Middleware(auth.Authenticate{}).Name("account.sessions.logout-others")

	admin := route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{})
	admin.Get("/", dashboard.Show).Name("dashboard")
	admin.Get("/subscriptions", subscriptions.Index).Name("subscriptions.index")
	admin.Post("/subscriptions/manual", subscriptions.Manual).Name("subscriptions.manual")
	admin.Put("/subscriptions/{subscription}", subscriptions.Action).Name("subscriptions.update")
	admin.Post("/subscriptions/bulk", subscriptions.Bulk).Name("subscriptions.bulk")
	admin.Delete("/subscriptions/{subscription}", subscriptions.Destroy).Name("subscriptions.destroy")
	admin.Get("/customers", customers.Index).Name("customers.index")
	admin.Get("/customers/{customer}", customers.Show).Name("customers.show")
	admin.Post("/customers/{customer}/suspension", customers.Suspension).Name("customers.suspension")
	admin.Post("/customers/{customer}/sessions/revoke", customers.RevokeSessions).Name("customers.sessions.revoke")
	admin.Post("/customers/{customer}/notes", customers.AddNote).Name("customers.notes")
	admin.Get("/customers/{customer}/export", customers.Export).Name("customers.export")
	admin.Get("/plans", plans.Index).Name("plans.index")
	admin.Post("/plans", plans.Store).Name("plans.store")
	admin.Put("/plans/{plan}", plans.Update).Name("plans.update")
	admin.Delete("/plans/{plan}", plans.Destroy).Name("plans.destroy")
	admin.Get("/profiles", profiles.AdminIndex).Name("profiles.index")
	admin.Post("/customers/{customer}/profiles/revoke", profiles.AdminRevokeCustomer).Name("customers.profiles.revoke")
	admin.Put("/profiles/{profile}", profiles.AdminUpdate).Name("profiles.update")
	admin.Get("/profiles/{profile}/history", profiles.AdminHistory).Name("profiles.history")
	admin.Get("/profile-limit-requests", profiles.LimitRequests).Name("profile-limit-requests.index")
	admin.Put("/profile-limit-requests/{request}", profiles.ReviewLimit).Name("profile-limit-requests.update")
	admin.Get("/nodes", nodes.Index).Name("nodes.index")
	admin.Post("/nodes", nodes.Store).Name("nodes.store")
	admin.Put("/nodes/{node}", nodes.Update).Name("nodes.update")
	admin.Get("/payments", payments.Index).Name("payments.index")
	admin.Get("/support", support.AdminIndex).Name("support.index")
	admin.Put("/support/{ticket}", support.AdminUpdate).Name("support.update")
	admin.Post("/support/{ticket}/messages", support.AdminReply).Name("support.messages.store")
	admin.Get("/announcements", support.Announcements).Name("announcements.index")
	admin.Post("/announcements", support.AnnouncementStore).Name("announcements.store")
	admin.Put("/announcements/{announcement}", support.AnnouncementPublish).Name("announcements.publish")
	admin.Get("/audit", support.AuditIndex).Name("audit.index")
	admin.Get("/audit/export", support.AuditExport).Name("audit.export")
	admin.Get("/payments/export", payments.Export).Name("payments.export")
	admin.Put("/payments/{payment}", payments.Review).Name("payments.review")
	admin.Put("/payments/{payment}/refund", payments.ReviewRefund).Name("payments.refund.review")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
