package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransportStopsTable(ctx context.Context) error {
	return schema.Create(ctx, "transport_stops", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("route_id").References("transport_routes", "id").CascadeOnDelete()
		table.String("name").Length(100)
		table.Integer("sequence")
		table.String("address").Length(255).Nullable()
		table.Timestamps()

		table.Unique("route_id", "sequence")
	})
}
