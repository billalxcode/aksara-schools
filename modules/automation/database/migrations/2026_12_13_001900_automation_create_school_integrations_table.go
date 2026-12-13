package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolIntegrationsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_integrations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("provider").Length(60)
		table.String("category").Length(40)
		table.Text("config")
		table.Enum("status", "enabled", "disabled").Default("disabled")
		table.Timestamps()

		table.Unique("school_id", "provider")
		table.Index("school_id")
	})
}
