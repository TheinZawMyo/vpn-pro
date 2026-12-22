package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserIDToCustomersTable(ctx context.Context) error {
	return schema.Alter(ctx, "customers", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Unique().Constrained().NullOnDelete()
	})
}
