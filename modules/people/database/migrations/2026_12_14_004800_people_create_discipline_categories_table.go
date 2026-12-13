package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDisciplineCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "discipline_categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Enum("severity", "minor", "moderate", "major").Default("minor")
		table.Integer("points").Default(0)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
