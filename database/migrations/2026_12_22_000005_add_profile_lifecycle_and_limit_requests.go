package migrations

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addProfileLifecycleAndLimitRequests(ctx context.Context) error {
	if err := schema.Alter(ctx, "access_keys", func(table *schema.Blueprint) {
		table.String("protocol").Default("outline")
		table.String("region_code").Default("*")
		table.String("status").Default("active")
		table.String("idempotency_key").Nullable().Unique()
		table.String("public_key").Nullable()
		table.String("assigned_node_id").Nullable()
		table.Timestamp("last_config_retrieved_at").Nullable()
		table.Timestamp("last_activity_at").Nullable()
		table.Timestamp("revocation_requested_at").Nullable()
		table.Index("customer_id", "status")
		table.Index("region_code", "status")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.Integer("profile_limit_override").Nullable()
		table.Text("profile_limit_override_reason").Nullable()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "profile_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("access_key_id").Constrained().CascadeOnDelete()
		table.ForeignID("actor_user_id").Nullable().References("users").NullOnDelete()
		table.String("action")
		table.String("from_status").Nullable()
		table.String("to_status").Nullable()
		table.Text("reason").Nullable()
		table.Timestamp("created_at")
		table.Index("access_key_id", "created_at")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "profile_limit_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.ForeignID("subscription_id").Constrained().CascadeOnDelete()
		table.Integer("requested_limit")
		table.Text("reason")
		table.String("status").Default("pending")
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Timestamps()
		table.Index("status", "created_at")
	}); err != nil {
		return err
	}

	profiles, err := model.Query[models.AccessKey]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range profiles {
		if profiles[i].RevokedAt != nil {
			profiles[i].Status = models.ProfileRevoked
		}
		if err := model.Save(ctx, &profiles[i]); err != nil {
			return err
		}
	}
	return nil
}
