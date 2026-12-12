package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolBrandingTable(ctx context.Context) error {
	return schema.Create(ctx, "school_branding", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.Unique("school_id")
		table.String("display_name").Length(100).Nullable()
		table.String("tagline").Length(150).Nullable()
		table.String("motto").Length(150).Nullable()
		table.String("theme").Length(40).Default("default")
		table.Timestamps()
	})
}
