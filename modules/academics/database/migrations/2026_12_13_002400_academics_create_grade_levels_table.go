package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGradeLevelsTable(ctx context.Context) error {
	return schema.Create(ctx, "grade_levels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(20)
		table.String("name").Length(50)
		table.Integer("sequence").Default(0)
		table.Enum("status", "active", "inactive").Default("active")
		table.Timestamps()

		table.Unique("school_id", "code")
		table.Index("school_id", "sequence")
	})
}
