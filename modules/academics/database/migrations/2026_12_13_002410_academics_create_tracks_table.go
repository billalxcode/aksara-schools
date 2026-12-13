package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTracksTable(ctx context.Context) error {
	return schema.Create(ctx, "tracks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(20)
		table.String("name").Length(100)
		table.Enum("level", "sma", "smk")
		table.Enum("type", "science", "social", "language", "religious", "sports_arts", "vocational", "custom")
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
