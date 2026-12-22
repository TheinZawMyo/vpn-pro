package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "access_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.ForeignID("subscription_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("outline_key_id").Unique()
		table.Text("access_url")
		table.BigInteger("bytes_used").Default(0)
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
}
