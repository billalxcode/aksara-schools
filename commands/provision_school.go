package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/modules/identity"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

// ProvisionSchool creates a school with its first administrator.
type ProvisionSchool struct {
	name, shortName, slug, schoolType, timezone, locale string
	adminName, adminEmail, adminPassword                string
}

func (*ProvisionSchool) Name() string        { return "school:provision" }
func (*ProvisionSchool) Description() string { return "Create a school with its first admin account" }

func (c *ProvisionSchool) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.name, "name", "", "School name")
	flags.StringVar(&c.shortName, "short-name", "", "School short name")
	flags.StringVar(&c.slug, "slug", "", "School slug and subdomain")
	flags.StringVar(&c.schoolType, "type", "", "School type: sd, smp, sma, or smk")
	flags.StringVar(&c.timezone, "timezone", "Asia/Jakarta", "School timezone")
	flags.StringVar(&c.locale, "locale", "id", "School locale")
	flags.StringVar(&c.adminName, "admin-name", "", "First admin name")
	flags.StringVar(&c.adminEmail, "admin-email", "", "First admin email")
	flags.StringVar(&c.adminPassword, "admin-password", "", "First admin password (temporary: prefer the admin UI later)")
}

func (c *ProvisionSchool) Run(ctx context.Context, out *console.Console) error {
	result, err := identity.ProvisionSchool(ctx, identity.ProvisionSchoolInput{
		School: platform.CreateSchoolInput{
			Name:      c.name,
			ShortName: c.shortName,
			Slug:      c.slug,
			Type:      platformmodels.SchoolType(c.schoolType),
			Timezone:  c.timezone,
			Locale:    c.locale,
		},
		Admin: identity.ProvisionAdminInput{
			Name:     c.adminName,
			Email:    c.adminEmail,
			Password: c.adminPassword,
		},
	})
	if err != nil {
		return err
	}

	out.Successf(
		"Sekolah %s (%d) dibuat dengan slug %s dan admin %s.",
		result.School.Name, result.School.ID, result.School.Slug, result.Admin.Email,
	)

	return nil
}
