package policies

import (
	"context"

	"go.laravel.com/auth"

	appmodels "app/models"
	"app/modules/identity"
	identitymodels "app/modules/identity/models"
)

// ViewRoles lets a member with the view permission list roles.
func ViewRoles() auth.Ability[appmodels.User] {
	return identity.Ability("identity.roles.view")
}

// ManageRoles lets a member with the manage permission change custom roles.
func ManageRoles() auth.Ability[appmodels.User] {
	return identity.Ability("identity.roles.manage")
}

// UpdateRole allows managing only custom, unlocked roles.
func UpdateRole(role *identitymodels.Role) auth.Ability[appmodels.User] {
	return func(ctx context.Context, _ *appmodels.User) error {
		if err := identity.Authorize(ctx, "identity.roles.manage"); err != nil {
			return err
		}

		return auth.Allow(role.Type == identitymodels.RoleTypeCustom && !role.IsLocked)
	}
}
