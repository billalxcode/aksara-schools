package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDisciplineIncidentsTable(ctx context.Context) error {
	return schema.Create(ctx, "discipline_incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("category_id").References("discipline_categories", "id").RestrictOnDelete()
		table.BigInteger("reported_by").Nullable()
		table.Foreign("reported_by").References("users", "id").NullOnDelete()
		table.Date("occurred_on")
		table.Text("description")
		table.Text("action_taken").Nullable()
		table.Integer("points")
		table.Enum("status", "open", "resolved", "closed").Default("open")
		table.Timestamp("resolved_at").Nullable()
		table.BigInteger("resolved_by").Nullable()
		table.Foreign("resolved_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "student_id", "status")
		table.Index("occurred_on")
	})
}
