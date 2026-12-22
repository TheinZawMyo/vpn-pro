package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAccountPreferencesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("locale").Default("en")
		table.Boolean("notifications_enabled").Default(true)
		table.Timestamp("terms_accepted_at").Nullable()
		table.Timestamp("privacy_accepted_at").Nullable()
		table.Timestamp("account_deletion_requested_at").Nullable()
	})
}
