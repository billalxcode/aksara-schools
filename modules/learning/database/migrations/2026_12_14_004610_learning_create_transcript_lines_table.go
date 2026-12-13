package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTranscriptLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "transcript_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("transcript_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.Decimal("numeric_score", 5, 2).Nullable()
		table.String("letter_grade").Length(5).Nullable()
		table.Text("narrative").Nullable()
		table.Timestamps()

		table.Unique("transcript_id", "subject_id")
	})
}
