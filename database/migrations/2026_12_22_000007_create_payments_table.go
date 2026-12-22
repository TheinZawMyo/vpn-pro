package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("customer_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").References("subscription_plans").RestrictOnDelete()
		table.String("plan_name")
		table.String("billing_period")
		table.Integer("duration_months")
		table.Integer("max_profiles")
		table.Integer("grace_period_days").Default(0)
		table.JSON("entitlements").Default("{}")
		table.ForeignID("subscription_id").Nullable().References("subscriptions").NullOnDelete()
		table.BigInteger("amount")
		table.String("currency").Length(3).Default("MMK")
		table.String("method")
		table.String("transaction_reference")
		table.Text("customer_note").Nullable()
		table.String("status").Default("pending")
		table.Text("review_reason").Nullable()
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.String("refund_status").Nullable()
		table.Text("refund_request_reason").Nullable()
		table.Timestamp("refund_requested_at").Nullable()
		table.Text("refund_review_reason").Nullable()
		table.ForeignID("refund_reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("refund_reviewed_at").Nullable()
		table.String("idempotency_key").Unique()
		table.Timestamps()
		table.Index("customer_id", "status", "created_at")
		table.Index("status", "created_at")
	}); err != nil {
		return err
	}
	if _, err := db.Table("subscription_plans").Update(ctx, db.Values{"currency": "MMK"}); err != nil {
		return err
	}
	_, err := db.Table("subscriptions").Update(ctx, db.Values{"currency": "MMK"})
	return err
}
