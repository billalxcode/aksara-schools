package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCurriculaTable(ctx context.Context) error {
	return schema.Create(ctx, "curricula", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Enum("type", "merdeka", "custom", "others")
		table.BigInteger("source_template_id").Nullable()
		table.Foreign("source_template_id").References("curricula", "id").NullOnDelete()
		table.Enum("status", "draft", "published", "archived").Default("draft")
		table.Timestamps()

		table.Unique("school_id", "academic_year_id", "name")
		table.Index("source_template_id")
	})
}
