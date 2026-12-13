package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExtracurricularsTable(ctx context.Context) error {
	return schema.Create(ctx, "extracurriculars", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Text("description").Nullable()
		table.String("category").Length(60).Nullable()
		table.BigInteger("advisor_id").Nullable()
		table.Foreign("advisor_id").References("teachers", "id").NullOnDelete()
		table.Enum("status", "active", "inactive").Default("active")
		table.Timestamps()

		table.Index("school_id", "name")
		table.Index("advisor_id")
	})
}
