package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolDomainsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_domains", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("domain").Unique()
		table.Enum("type", "subdomain", "custom")
		table.Boolean("is_primary").Default(false)
		table.Timestamp("verified_at").Nullable()
		table.String("dns_status").Nullable()
		table.Timestamps()

		table.Index("school_id")
	})
}
