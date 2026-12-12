package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/platform/models"
)

// PlatformAdmin makes an active admin with a new user.
var PlatformAdmin = factory.New(func(_ *factory.Faker) models.PlatformAdmin {
	return models.PlatformAdmin{
		Role:     models.PlatformRoleAdmin,
		IsActive: true,
	}
}).For("user", corefactories.User)

// SupportAdmin makes an active support administrator.
func SupportAdmin(_ *factory.Faker, admin *models.PlatformAdmin) {
	admin.Role = models.PlatformRoleSupport
}

// Inactive revokes platform access without deleting the row.
func Inactive(_ *factory.Faker, admin *models.PlatformAdmin) {
	admin.IsActive = false
}
