package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssessmentCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "assessment_categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
