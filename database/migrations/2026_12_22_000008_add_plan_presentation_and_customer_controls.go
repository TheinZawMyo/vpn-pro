package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPlanPresentationAndCustomerControls(ctx context.Context) error {
	if err := schema.Alter(ctx, "subscription_plans", func(table *schema.Blueprint) {
		table.Text("description").Default("")
		table.Boolean("is_visible").Default(true)
		table.Timestamp("effective_at").Nullable()
		table.Integer("version").Default(1)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
		table.Text("suspension_reason").Nullable()
		table.ForeignID("suspended_by").Nullable().References("users").NullOnDelete()
	})
}
