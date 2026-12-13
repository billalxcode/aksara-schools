package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountingAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "accounting_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(20)
		table.String("name").Length(100)
		table.Enum("type", "asset", "liability", "equity", "revenue", "expense")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
