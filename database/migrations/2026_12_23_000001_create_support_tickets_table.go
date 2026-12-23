package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSupportTicketsTable(ctx context.Context) error {
	return schema.Create(ctx, "support_tickets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.String("subject").Length(160)
		table.String("status").Default("open")
		table.String("priority").Default("normal")
		table.ForeignID("assigned_to").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("status", "priority", "updated_at")
		table.Index("customer_id", "created_at")
	})
}
