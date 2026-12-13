package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVendorsTable(ctx context.Context) error {
	return schema.Create(ctx, "vendors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(150)
		table.String("contact_name").Length(100).Nullable()
		table.String("phone").Length(30).Nullable()
		table.String("email").Length(150).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
