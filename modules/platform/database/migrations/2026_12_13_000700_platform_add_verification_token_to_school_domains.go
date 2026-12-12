package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addVerificationTokenToSchoolDomains(ctx context.Context) error {
	return schema.Alter(ctx, "school_domains", func(table *schema.Blueprint) {
		table.String("verification_token").Length(64).Nullable()
	})
}
