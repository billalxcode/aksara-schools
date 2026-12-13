package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCounselingCasesTable(ctx context.Context) error {
	return schema.Create(ctx, "counseling_cases", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.BigInteger("counselor_id").Nullable()
		table.Foreign("counselor_id").References("teachers", "id").NullOnDelete()
		table.Enum("category", "academic", "personal", "career", "social_emotional", "behavior", "family", "crisis", "group", "custom")
		table.Enum("urgency", "low", "normal", "high", "critical").Default("normal")
		table.Enum("status", "open", "active", "closed", "referred").Default("open")
		table.Date("opened_on")
		table.Date("closed_on").Nullable()
		table.Text("summary").Nullable()
		table.Timestamps()

		table.Index("school_id", "student_id")
		table.Index("counselor_id")
	})
}
