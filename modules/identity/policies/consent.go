package policies

import (
	"go.laravel.com/auth"

	appmodels "app/models"
	"app/modules/identity"
)

// ManageConsents lets a member with the consent permission manage consent
// records. Subject-level scope is not built yet.
func ManageConsents() auth.Ability[appmodels.User] {
	return identity.Ability("identity.consents.manage")
}
