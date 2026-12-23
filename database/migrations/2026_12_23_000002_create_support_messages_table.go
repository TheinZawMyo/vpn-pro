package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSupportMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "support_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("ticket_id").References("support_tickets").CascadeOnDelete()
		table.ForeignID("author_user_id").References("users").CascadeOnDelete()
		table.Text("body")
		table.Boolean("is_internal").Default(false)
		table.Timestamp("created_at")
		table.Index("ticket_id", "created_at")
	})
}
