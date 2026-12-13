package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "files", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("uploaded_by").Nullable().References("users", "id").NullOnDelete()
		table.String("disk").Length(20)
		table.String("path").Length(255).Unique()
		table.String("original_name").Length(255)
		table.String("mime_type").Length(100)
		table.BigInteger("size_bytes")
		table.String("checksum").Length(64)
		table.String("category").Length(60).Nullable()
		table.Timestamps()

		table.Index("school_id", "id")
		table.Index("uploaded_by")
		table.Index("category")
	})
}
