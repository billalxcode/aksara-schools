package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAcademicYearsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "academic_years", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("label").Length(20)
		table.Date("starts_on")
		table.Date("ends_on")
		table.Enum("status", "draft", "planning", "active", "locked", "completed", "archived").Default("draft")
		table.Timestamps()

		table.Unique("school_id", "label")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX academic_years_active_unique ON academic_years (school_id) WHERE status = 'active'`)

	return err
}
