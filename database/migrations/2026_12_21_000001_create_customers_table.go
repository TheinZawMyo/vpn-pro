package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("phone").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
}
