package customer

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/payments"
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
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	currentSubscription := subscriptionForDisplay(subscriptions, now)
	if currentSubscription != nil {
		if currentSubscription.StartsAt.After(now) {
			currentSubscription.Status = models.SubscriptionPending
		} else if currentSubscription.Status == models.SubscriptionActive && currentSubscription.EndsAt != nil && currentSubscription.EndsAt.Before(now) {
			graceEndsAt := currentSubscription.EndsAt.AddDate(0, 0, int(currentSubscription.GracePeriodDays))
			if currentSubscription.GracePeriodDays > 0 && now.Before(graceEndsAt) {
				currentSubscription.Status = models.SubscriptionPastDue
			} else {
				currentSubscription.Status = models.SubscriptionExpired
			}
		}
	}
	keys, err := model.Query[models.AccessKey]().
		WhereEq("customer_id", customer.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	limitRequests, err := model.Query[models.ProfileLimitRequest]().WhereEq("customer_id", customer.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	requestKey, err := profileRequestKey()
	if err != nil {
		return web.Fail(err)
	}
	paymentKey, err := payments.Key()
	if err != nil {
		return web.Fail(err)
	}
	plans, err := model.Query[models.SubscriptionPlan]().WhereEq("is_active", true).WhereEq("is_visible", true).OrderBy("duration_months").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	paymentHistory, err := model.Query[models.Payment]().WhereEq("customer_id", customer.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var allowedProtocols, allowedRegions []string
	var regionNodes []models.VPNNode
	if currentSubscription != nil {
		for _, protocol := range []string{"outline", "wireguard"} {
			if contains(currentSubscription.Entitlements.V.AllowedProtocols, protocol) {
				allowedProtocols = append(allowedProtocols, protocol)
			}
		}
		allowedRegions = currentSubscription.Entitlements.V.AllowedRegions
		nodes, err := model.Query[models.VPNNode]().OrderBy("region_code").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, node := range nodes {
			if !contains(allowedProtocols, node.Protocol) || !contains(allowedRegions, "*") && !contains(allowedRegions, node.RegionCode) {
				continue
			}
			regionNodes = append(regionNodes, node)
		}
	}
	announcements, err := model.Query[models.Announcement]().WhereEq("status", "published").WhereLe("starts_at", now).WhereRaw("(ends_at IS NULL OR ends_at > ?)", now).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customer/Dashboard", inertia.Props{
		"user":              user,
		"subscription":      currentSubscription,
		"profiles":          keys,
		"activeProfiles":    activeProfiles(keys),
		"availableProfiles": availableProfiles(keys, currentSubscription),
		"allowedProtocols":  allowedProtocols,
		"allowedRegions":    allowedRegions,
		"profileRequestKey": requestKey,
		"limitRequests":     limitRequests,
		"regionNodes":       regionNodes,
		"plans":             plans,
		"payments":          paymentHistory,
		"paymentRequestKey": paymentKey,
		"announcements":     announcements,
	})
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func Guide(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	return inertia.Render("Customer/Guide", inertia.Props{"user": user})
}

func CancelSubscription(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	subscription, err := model.Query[models.Subscription]().
		WhereEq("customer_id", customer.ID).
		WhereEq("status", models.SubscriptionActive).
		OrderByDesc("id").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	subscription.AutoRenew = false
	if subscription.EndsAt == nil {
		now := date.Now(r)
		subscription.Status = models.SubscriptionCancelled
		subscription.CancelledAt = &now
	} else {
		subscription.CancelAtPeriodEnd = true
	}
	if err := model.Save(r, &subscription); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Subscription cancellation is scheduled for the end of the current term.")
	return web.RedirectRoute("dashboard")
}

func subscriptionForDisplay(subscriptions []models.Subscription, now time.Time) *models.Subscription {
	for i := range subscriptions {
		subscription := &subscriptions[i]
		if subscription.StartsAt.After(now) || subscription.Status == models.SubscriptionCancelled || subscription.Status == models.SubscriptionRefunded {
			continue
		}
		if subscription.EndsAt == nil || !subscription.EndsAt.Before(now) {
			return subscription
		}
		if subscription.GracePeriodDays > 0 && now.Before(subscription.EndsAt.AddDate(0, 0, int(subscription.GracePeriodDays))) {
			return subscription
		}
	}
	if len(subscriptions) == 0 {
		return nil
	}
	return &subscriptions[0]
}

func activeProfiles(keys []models.AccessKey) int {
	active := 0
	for _, key := range keys {
		if key.Status != models.ProfileRevoked && key.Status != models.ProfileFailed {
			active++
		}
	}
	return active
}

func availableProfiles(keys []models.AccessKey, subscription *models.Subscription) int {
	if subscription == nil {
		return 0
	}
	limit := subscription.MaxProfiles
	if subscription.ProfileLimitOverride != nil {
		limit = *subscription.ProfileLimitOverride
	}
	available := int(limit) - activeProfiles(keys)
	if available < 0 {
		return 0
	}
	return available
}

func profileRequestKey() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create profile request key: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}
