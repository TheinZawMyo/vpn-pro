package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_user_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(100)
		table.String("resource_type").Length(100)
		table.BigInteger("resource_id").Default(0)
		table.Text("reason").Default("")
		table.Text("details").Default("")
		table.Timestamp("created_at")
		table.Index("resource_type", "resource_id")
		table.Index("action", "created_at")
	})
}
