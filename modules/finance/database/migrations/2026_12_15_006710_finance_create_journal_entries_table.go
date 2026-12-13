package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createJournalEntriesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "journal_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("number").Length(50).Nullable()
		table.Date("entry_date")
		table.String("description").Length(255)
		table.Enum("status", "draft", "posted", "reversed").Default("draft")
		table.Timestamp("posted_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "entry_date")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX journal_entries_number_unique ON journal_entries (school_id, number) WHERE number IS NOT NULL`)

	return err
}
