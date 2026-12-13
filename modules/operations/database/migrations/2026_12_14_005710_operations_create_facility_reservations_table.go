package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFacilityReservationsTable(ctx context.Context) error {
	return schema.Create(ctx, "facility_reservations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("facility_id").Constrained().CascadeOnDelete()
		table.BigInteger("booked_by").Nullable()
		table.Foreign("booked_by").References("users", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Text("purpose").Nullable()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Enum("status", "scheduled", "completed", "cancelled").Default("scheduled")
		table.Timestamps()

		table.Index("facility_id", "starts_at")
	})
}
