package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createGradeEntriesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "grade_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.Decimal("numeric_score", 5, 2).Nullable()
		table.String("letter_grade").Length(5).Nullable()
		table.String("competency").Length(50).Nullable()
		table.Text("narrative").Nullable()
		table.Enum("status", "draft", "published").Default("draft")
		table.BigInteger("entered_by").Nullable()
		table.Foreign("entered_by").References("users", "id").NullOnDelete()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "student_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX grade_entries_year_unique ON grade_entries (student_id, subject_id) WHERE term_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX grade_entries_term_unique ON grade_entries (student_id, subject_id, term_id) WHERE term_id IS NOT NULL`)

	return err
}
