package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addRoleToUsersTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("customer")
	}); err != nil {
		return err
	}

	_, err := db.Table("users").WhereEq("is_admin", true).Update(ctx, db.Values{"role": "super_admin"})
	return err
}
