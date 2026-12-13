package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCertificatesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "certificates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("certificate_type_id").Constrained().RestrictOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").NullOnDelete()
		table.String("number").Length(50).Nullable()
		table.String("title").Length(150)
		table.Text("description").Nullable()
		table.Date("issued_on")
		table.String("verification_code").Length(40).Nullable()
		table.Enum("status", "issued", "revoked").Default("issued")
		table.Timestamp("revoked_at").Nullable()
		table.String("revoke_reason").Length(255).Nullable()
		table.BigInteger("issued_by").Nullable()
		table.Foreign("issued_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "student_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX certificates_number_unique ON certificates (school_id, number) WHERE number IS NOT NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX certificates_verification_code_unique ON certificates (verification_code) WHERE verification_code IS NOT NULL`)

	return err
}
