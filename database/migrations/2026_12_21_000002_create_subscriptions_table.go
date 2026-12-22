package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.String("plan")
		table.BigInteger("amount")
		table.String("currency").Length(3)
		table.String("status")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at").Nullable()
		table.Timestamps()
		table.Index("status", "starts_at")
	})
}
