package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

type subscriptionPlanLifecycleRow struct {
	ID           int64
	Name         string
	Duration     int64 `db:"duration_months"`
	GraceDays    int64 `db:"grace_period_days"`
	Entitlements db.JSON[models.PlanEntitlements]
}

type subscriptionLifecycleRow struct {
	ID       int64
	Plan     string
	Duration int64 `db:"duration_months"`
}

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

	plans, err := db.Table("subscription_plans").Select("id", "name", "duration_months", "grace_period_days", "entitlements").Get[subscriptionPlanLifecycleRow](ctx)
	if err != nil {
		return err
	}
	for i := range plans {
		period := periodForDuration(plans[i].Duration)
		if len(plans[i].Entitlements.V.AllowedProtocols) == 0 {
			plans[i].Entitlements = db.JSON[models.PlanEntitlements]{V: models.DefaultPlanEntitlements()}
		}
		if _, err := db.Table("subscription_plans").WhereEq("id", plans[i].ID).Update(ctx, db.Values{
			"billing_period": period,
			"entitlements":   plans[i].Entitlements,
		}); err != nil {
			return err
		}
	}

	subscriptions, err := db.Table("subscriptions").Select("id", "plan", "duration_months").Get[subscriptionLifecycleRow](ctx)
	if err != nil {
		return err
	}
	for i := range subscriptions {
		period := periodForDuration(subscriptions[i].Duration)
		values := db.Values{"billing_period": period}
		for _, plan := range plans {
			if plan.Name == subscriptions[i].Plan && plan.Duration == subscriptions[i].Duration {
				values["entitlements"] = plan.Entitlements
				values["grace_period_days"] = plan.GraceDays
				break
			}
		}
		if _, err := db.Table("subscriptions").WhereEq("id", subscriptions[i].ID).Update(ctx, values); err != nil {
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
