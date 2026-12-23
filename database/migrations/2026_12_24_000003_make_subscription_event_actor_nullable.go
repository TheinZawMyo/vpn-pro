package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func makeSubscriptionEventActorNullable(ctx context.Context) error {
	return schema.Alter(ctx, "subscription_admin_events", func(table *schema.Blueprint) {
		table.ForeignID("actor_user_id").Nullable().Change()
	})
}
