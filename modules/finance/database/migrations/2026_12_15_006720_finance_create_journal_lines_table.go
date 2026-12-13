package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createJournalLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "journal_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("journal_entry_id").References("journal_entries", "id").CascadeOnDelete()
		table.ForeignID("account_id").References("accounting_accounts", "id").RestrictOnDelete()
		table.Decimal("debit", 15, 2).Default(0)
		table.Decimal("credit", 15, 2).Default(0)
		table.String("description").Length(255).Nullable()
		table.Timestamps()

		table.Check("journal_lines_side_check", "debit >= 0 AND credit >= 0 AND ((debit > 0 AND credit = 0) OR (credit > 0 AND debit = 0))")
		table.Index("journal_entry_id")
		table.Index("account_id")
	})
}
