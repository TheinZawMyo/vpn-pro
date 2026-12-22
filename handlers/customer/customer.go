package customer

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Dashboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}

	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	subscriptions, err := model.Query[models.Subscription]().
		WhereEq("customer_id", customer.ID).
		OrderByDesc("id").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(subscriptions) > 0 && subscriptions[0].Status == "active" && subscriptions[0].EndsAt != nil && subscriptions[0].EndsAt.Before(date.Now(r)) {
		subscriptions[0].Status = "expired"
	}
	keys, err := model.Query[models.AccessKey]().
		WhereEq("customer_id", customer.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customer/Dashboard", inertia.Props{
		"user":              user,
		"subscription":      firstSubscription(subscriptions),
		"profiles":          keys,
		"activeProfiles":    activeProfiles(keys),
		"availableProfiles": availableProfiles(keys, firstSubscription(subscriptions)),
	})
}

func firstSubscription(subscriptions []models.Subscription) *models.Subscription {
	if len(subscriptions) == 0 {
		return nil
	}
	return &subscriptions[0]
}

func activeProfiles(keys []models.AccessKey) int {
	active := 0
	for _, key := range keys {
		if key.RevokedAt == nil {
			active++
		}
	}
	return active
}

func availableProfiles(keys []models.AccessKey, subscription *models.Subscription) int {
	if subscription == nil {
		return 0
	}
	available := int(subscription.MaxProfiles) - activeProfiles(keys)
	if available < 0 {
		return 0
	}
	return available
}
