package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTermsTable(ctx context.Context) error {
	return schema.Create(ctx, "terms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.String("name").Length(50)
		table.Integer("sequence")
		table.Date("starts_on")
		table.Date("ends_on")
		table.Enum("status", "draft", "planning", "active", "locked", "completed", "archived").Default("draft")
		table.Timestamps()

		table.Unique("academic_year_id", "sequence")
		table.Index("school_id")
	})
}
