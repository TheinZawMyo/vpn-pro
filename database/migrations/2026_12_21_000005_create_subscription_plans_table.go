package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "subscription_plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("duration_months")
		table.BigInteger("amount")
		table.String("currency").Length(3)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Index("is_active", "duration_months")
	})
}
