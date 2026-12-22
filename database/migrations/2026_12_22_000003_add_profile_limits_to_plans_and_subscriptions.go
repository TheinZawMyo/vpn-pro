package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileLimitsToPlansAndSubscriptions(ctx context.Context) error {
	if err := schema.Alter(ctx, "subscription_plans", func(table *schema.Blueprint) {
		table.Integer("max_profiles").Default(3)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.Integer("max_profiles").Default(3)
	})
}
