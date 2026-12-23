package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnnouncementsTable(ctx context.Context) error {
	return schema.Create(ctx, "announcements", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(160)
		table.Text("body")
		table.String("severity").Default("info")
		table.String("status").Default("draft")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.ForeignID("published_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("status", "starts_at", "ends_at")
	})
}
