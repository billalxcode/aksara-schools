package policies

import (
	"go.laravel.com/auth"

	appmodels "app/models"
	"app/modules/identity"
)

// ManageAPITokens lets a member with the token permission issue and revoke
// API tokens.
func ManageAPITokens() auth.Ability[appmodels.User] {
	return identity.Ability(identity.PermissionAPITokensManage)
}
