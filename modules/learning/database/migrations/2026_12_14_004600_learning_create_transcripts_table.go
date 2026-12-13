package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTranscriptsTable(ctx context.Context) error {
	return schema.Create(ctx, "transcripts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.Enum("status", "draft", "published", "revoked").Default("draft")
		table.Text("notes").Nullable()
		table.BigInteger("generated_by").Nullable()
		table.Foreign("generated_by").References("users", "id").NullOnDelete()
		table.Timestamp("generated_at").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Unique("student_id", "academic_year_id")
		table.Index("school_id", "student_id")
	})
}
