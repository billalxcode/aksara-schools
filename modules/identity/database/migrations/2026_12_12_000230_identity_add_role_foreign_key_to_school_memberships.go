package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleForeignKeyToSchoolMemberships(ctx context.Context) error {
	return schema.Alter(ctx, "school_memberships", func(table *schema.Blueprint) {
		table.Foreign("role_id").References("roles", "id").RestrictOnDelete()
	})
}
