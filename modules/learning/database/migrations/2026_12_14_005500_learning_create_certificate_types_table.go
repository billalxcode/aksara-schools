package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCertificateTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "certificate_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Text("description").Nullable()
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
