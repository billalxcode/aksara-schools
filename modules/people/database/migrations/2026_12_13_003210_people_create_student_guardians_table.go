package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createStudentGuardiansTable(ctx context.Context) error {
	if err := schema.Create(ctx, "student_guardians", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("guardian_id").Constrained().CascadeOnDelete()
		table.Boolean("is_primary").Default(false)
		table.Boolean("is_emergency").Default(false)
		table.Boolean("receives_billing").Default(false)
		table.Boolean("can_pickup").Default(false)
		table.Timestamps()

		table.Unique("student_id", "guardian_id")
		table.Index("guardian_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX student_guardians_primary_unique ON student_guardians (student_id) WHERE is_primary`)

	return err
}
