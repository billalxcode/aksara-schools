package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReleasesTable(ctx context.Context) error {
	return schema.Create(ctx, "releases", func(table *schema.Blueprint) {
		table.ID()
		table.String("version").Length(50)
		table.String("title").Length(150)
		table.Text("notes").Nullable()
		table.Enum("status", "draft", "published").Default("draft")
		table.Timestamp("released_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Unique("version")
		table.Index("status", "released_at")
	})
}
