package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCounselingSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "counseling_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("case_id").References("counseling_cases", "id").CascadeOnDelete()
		table.BigInteger("counselor_id").Nullable()
		table.Foreign("counselor_id").References("teachers", "id").NullOnDelete()
		table.Timestamp("scheduled_at").Nullable()
		table.Timestamp("held_at").Nullable()
		table.Text("notes").Nullable()
		table.Enum("status", "scheduled", "completed", "cancelled", "no_show").Default("scheduled")
		table.Timestamps()

		table.Index("case_id")
	})
}
