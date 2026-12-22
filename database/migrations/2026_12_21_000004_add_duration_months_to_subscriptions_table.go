package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDurationMonthsToSubscriptionsTable(ctx context.Context) error {
	return schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.Integer("duration_months").Default(1)
	})
}
