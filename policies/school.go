package policies

import (
	"context"

	"go.laravel.com/auth"

	appmodels "app/models"
	"app/modules/identity"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

// UpdateSchool allows a member with the update permission to edit the profile
// of the school in their tenant context.
func UpdateSchool(school *platformmodels.School) auth.Ability[appmodels.User] {
	return func(ctx context.Context, _ *appmodels.User) error {
		if err := identity.Authorize(ctx, platform.PermissionSchoolUpdate); err != nil {
			return err
		}

		current, ok := platform.SchoolFrom(ctx)
		if !ok || current.ID != school.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
