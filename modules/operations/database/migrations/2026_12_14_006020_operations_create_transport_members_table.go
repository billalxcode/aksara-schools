package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransportMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "transport_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("route_id").References("transport_routes", "id").CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.BigInteger("stop_id").Nullable()
		table.Foreign("stop_id").References("transport_stops", "id").NullOnDelete()
		table.Date("joined_on")
		table.Date("left_on").Nullable()
		table.Enum("status", "active", "left").Default("active")
		table.Timestamps()

		table.Unique("route_id", "student_id")
		table.Index("student_id")
	})
}
