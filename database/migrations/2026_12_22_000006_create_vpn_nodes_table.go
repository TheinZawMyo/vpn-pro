package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVPNNodesTable(ctx context.Context) error {
	return schema.Create(ctx, "vpn_nodes", func(table *schema.Blueprint) {
		table.ID()
		table.String("node_key").Unique()
		table.String("name")
		table.String("protocol")
		table.String("region_code").Length(3)
		table.String("country")
		table.String("city").Nullable()
		table.Boolean("city_verified").Default(false)
		table.String("endpoint")
		table.String("status").Default("offline")
		table.Text("maintenance_note").Nullable()
		table.Integer("capacity").Default(0)
		table.Integer("allocated").Default(0)
		table.Integer("latency_ms").Nullable()
		table.Timestamp("latency_checked_at").Nullable()
		table.Timestamp("last_heartbeat_at").Nullable()
		table.Timestamps()
		table.Index("protocol", "region_code", "status")
		table.Index("status", "allocated", "capacity")
	})
}
