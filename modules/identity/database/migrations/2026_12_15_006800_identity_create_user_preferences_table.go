package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserPreferencesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_preferences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Unique("user_id")
		table.Boolean("reduced_motion").Default(false)
		table.Boolean("high_contrast").Default(false)
		table.Integer("font_scale").Default(100)
		table.Boolean("screen_reader_hints").Default(false)
		table.Timestamps()

		table.Check("user_preferences_font_scale_check", "font_scale >= 100 AND font_scale <= 200")
	})
}
