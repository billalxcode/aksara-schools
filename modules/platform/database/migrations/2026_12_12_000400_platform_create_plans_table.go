package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(40).Unique()
		table.String("name").Length(100)
		table.Decimal("price_per_student", 15, 2).Default(0)
		table.Decimal("price_per_teacher", 15, 2).Default(0)
		table.Decimal("price_per_staff", 15, 2).Default(0)
		table.String("currency").Length(3).Default("IDR")
		table.Enum("billing_period", "monthly", "yearly", "custom").Default("monthly")
		table.Boolean("is_custom").Default(false)
		table.Enum("status", "active", "inactive").Default("active")
		table.Timestamps()
	})
}
