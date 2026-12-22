package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addSubscriptionLifecycleEntitlements(ctx context.Context) error {
	if err := schema.Alter(ctx, "subscription_plans", func(table *schema.Blueprint) {
		table.String("billing_period").Default("monthly")
		table.Integer("grace_period_days").Default(0)
		table.JSON("entitlements").Default("{}")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.String("billing_period").Default("monthly")
		table.Integer("grace_period_days").Default(0)
		table.JSON("entitlements").Default("{}")
		table.Boolean("auto_renew").Default(false)
		table.Boolean("cancel_at_period_end").Default(false)
		table.Timestamp("cancelled_at").Nullable()
	}); err != nil {
		return err
	}

	plans, err := model.Query[models.SubscriptionPlan]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range plans {
		plans[i].BillingPeriod = periodForDuration(plans[i].DurationMonths)
		if len(plans[i].Entitlements.V.AllowedProtocols) == 0 {
			plans[i].Entitlements.V = models.DefaultPlanEntitlements()
		}
		if err := model.Save(ctx, &plans[i]); err != nil {
			return err
		}
	}

	subscriptions, err := model.Query[models.Subscription]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range subscriptions {
		subscriptions[i].BillingPeriod = periodForDuration(subscriptions[i].DurationMonths)
		for _, plan := range plans {
			if plan.Name == subscriptions[i].Plan && plan.DurationMonths == subscriptions[i].DurationMonths {
				subscriptions[i].Entitlements = plan.Entitlements
				subscriptions[i].GracePeriodDays = plan.GracePeriodDays
				break
			}
		}
		if err := model.Save(ctx, &subscriptions[i]); err != nil {
			return err
		}
	}

	_, err = db.Table("subscriptions").WhereEq("max_profiles", 0).Update(ctx, db.Values{"max_profiles": 3})
	return err
}

func periodForDuration(months int64) models.BillingPeriod {
	switch months {
	case 3:
		return models.BillingQuarterly
	case 6:
		return models.BillingSemiannual
	case 12:
		return models.BillingAnnual
	default:
		return models.BillingMonthly
	}
}
