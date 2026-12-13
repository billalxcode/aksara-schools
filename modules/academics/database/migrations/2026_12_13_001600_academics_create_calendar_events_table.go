package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCalendarEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "calendar_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Text("description").Nullable()
		table.String("location").Length(255).Nullable()
		table.String("type").Length(40).Default("event")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Boolean("all_day").Default(false)
		table.Enum("visibility", "school", "private").Default("school")
		table.Timestamps()

		table.Index("school_id", "starts_at")
		table.Index("school_id", "visibility")
		table.Index("created_by")
	})
}
