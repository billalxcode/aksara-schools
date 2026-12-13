package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransportRoutesTable(ctx context.Context) error {
	return schema.Create(ctx, "transport_routes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
