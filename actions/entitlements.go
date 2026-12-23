package actions

import (
	"context"
	"strings"
	"time"

	"app/models"
	"go.laravel.com/model"
)

// HasActiveEntitlement reports whether the customer has an active, unexpired
// subscription term that includes the protocol and region. It is derived from
// subscription timestamps and grace settings so a delayed expiry job cannot
// keep serving an already-ended term.
func HasActiveEntitlement(ctx context.Context, customerID int64, protocol, region string, now time.Time) (bool, error) {
	subscriptions, err := model.Query[models.Subscription]().
		WhereEq("customer_id", customerID).
		WhereIn("status", []string{string(models.SubscriptionActive), string(models.SubscriptionPastDue)}).
		OrderByDesc("ends_at").
		Get(ctx)
	if err != nil {
		return false, err
	}
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	region = strings.ToUpper(strings.TrimSpace(region))
	for _, subscription := range subscriptions {
		if subscription.StartsAt.After(now) {
			continue
		}
		if subscription.EndsAt != nil && now.After(subscription.EndsAt.AddDate(0, 0, int(subscription.GracePeriodDays))) {
			continue
		}
		if !containsString(subscription.Entitlements.V.AllowedProtocols, protocol) {
			continue
		}
		if region != "" && region != "*" && !containsString(subscription.Entitlements.V.AllowedRegions, "*") && !containsString(subscription.Entitlements.V.AllowedRegions, region) {
			continue
		}
		return true, nil
	}
	return false, nil
}

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}
