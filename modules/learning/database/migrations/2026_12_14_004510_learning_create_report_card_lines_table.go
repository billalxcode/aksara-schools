package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReportCardLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "report_card_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("report_card_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.Decimal("numeric_score", 5, 2).Nullable()
		table.String("letter_grade").Length(5).Nullable()
		table.String("competency").Length(50).Nullable()
		table.Text("narrative").Nullable()
		table.Timestamps()

		table.Unique("report_card_id", "subject_id")
	})
}
