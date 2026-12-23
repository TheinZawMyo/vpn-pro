package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProviderPaymentProcessing(ctx context.Context) error {
	if err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("provider").Default("manual")
		table.String("merchant_reference").Nullable().Unique()
		table.String("provider_payment_id").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.Text("failure_reason").Nullable()
		table.Index("provider", "provider_payment_id")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "payment_provider_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("provider")
		table.String("event_id")
		table.String("event_type")
		table.ForeignID("payment_id").Nullable().References("payments").NullOnDelete()
		table.String("status")
		table.String("payload_hash")
		table.Timestamp("received_at")
		table.Timestamp("processed_at").Nullable()
		table.Timestamp("created_at")
		table.Unique("provider", "event_id")
		table.Index("payment_id", "created_at")
	})
}
