package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("title").Length(150)
		table.Text("description").Nullable()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.String("location").Length(255).Nullable()
		table.Boolean("is_public").Default(false)
		table.Integer("capacity").Nullable()
		table.Enum("status", "draft", "published", "cancelled", "archived").Default("draft")
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "starts_at")
		table.Index("school_id", "status")
	})
}
