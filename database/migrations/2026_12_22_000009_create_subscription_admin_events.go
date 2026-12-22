package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSubscriptionAdminEvents(ctx context.Context) error {
	return schema.Create(ctx, "subscription_admin_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subscription_id").Constrained().CascadeOnDelete()
		table.ForeignID("actor_user_id").References("users").RestrictOnDelete()
		table.String("action")
		table.Text("reason")
		table.Text("details").Default("")
		table.Timestamps()
		table.Index("subscription_id", "created_at")
	})
}
