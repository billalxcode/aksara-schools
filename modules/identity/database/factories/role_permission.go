package factories

import (
	"go.laravel.com/factory"

	"app/modules/identity/models"
)

// RolePermission grants a new permission to a new role.
var RolePermission = factory.New(func(_ *factory.Faker) models.RolePermission {
	return models.RolePermission{}
}).For("role", Role).For("permission", Permission)
