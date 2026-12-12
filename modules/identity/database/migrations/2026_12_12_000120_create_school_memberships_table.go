package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolMembershipsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("role_id").Nullable()
		table.String("status").Default("active")
		table.ForeignID("invited_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamp("joined_at").Nullable()
		table.Timestamps()

		table.Unique("user_id")
		table.Unique("school_id", "user_id")
		table.Index("school_id")
		table.Index("role_id")
	})
}
