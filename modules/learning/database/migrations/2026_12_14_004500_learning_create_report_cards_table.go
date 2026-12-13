package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReportCardsTable(ctx context.Context) error {
	return schema.Create(ctx, "report_cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.ForeignID("term_id").Constrained().CascadeOnDelete()
		table.Enum("status", "draft", "published", "archived").Default("draft")
		table.Text("homeroom_note").Nullable()
		table.Text("principal_note").Nullable()
		table.BigInteger("generated_by").Nullable()
		table.Foreign("generated_by").References("users", "id").NullOnDelete()
		table.Timestamp("generated_at").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Unique("student_id", "term_id")
		table.Index("school_id", "class_id", "term_id")
	})
}
