package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGuardiansTable(ctx context.Context) error {
	return schema.Create(ctx, "guardians", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable()
		table.Foreign("user_id").References("users", "id").NullOnDelete()
		table.String("name").Length(150)
		table.Enum("relationship", "father", "mother", "guardian", "grandparent", "sibling", "relative", "foster", "other")
		table.String("email").Length(150).Nullable()
		table.String("phone").Length(30).Nullable()
		table.Timestamp("verified_at").Nullable()
		table.Timestamps()

		table.Index("school_id")
		table.Index("user_id")
	})
}
