package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	plans, err := model.Query[models.SubscriptionPlan]().
		WhereEq("is_active", true).
		OrderBy("duration_months").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"plans": plans,
		"user":  models.CurrentUser(r),
	})
}
