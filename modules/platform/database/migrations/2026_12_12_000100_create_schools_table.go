package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolsTable(ctx context.Context) error {
	return schema.Create(ctx, "schools", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("short_name").Nullable()
		table.String("slug").Unique()
		table.Enum("school_type", "sd", "smp", "sma", "smk")
		table.String("legal_name").Nullable()
		table.String("npsn").Nullable().Index()
		table.String("accreditation").Nullable()
		table.JSONB("address").Nullable()
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.String("status").Default("active")
		table.String("timezone").Default("Asia/Jakarta")
		table.String("locale").Default("id")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()
	})
}
