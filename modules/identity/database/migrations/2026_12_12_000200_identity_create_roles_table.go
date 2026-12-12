package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createRolesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().CascadeOnDelete()
		table.String("key").Length(64)
		table.String("name").Length(100)
		table.Enum("type", "built_in", "custom")
		table.Boolean("is_locked").Default(false)
		table.Timestamps()

		table.Index("school_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX roles_key_builtin_unique ON roles ("key") WHERE school_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX roles_school_key_unique ON roles (school_id, "key") WHERE school_id IS NOT NULL`)

	return err
}
