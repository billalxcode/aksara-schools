package factories

import (
	"go.laravel.com/factory"

	"app/modules/identity/models"
	platformfactories "app/modules/platform/database/factories"
)

func roleDefinition(fake *factory.Faker) models.Role {
	return models.Role{
		Key:  fake.Unique().Slug(),
		Name: fake.Name(),
		Type: models.RoleTypeCustom,
	}
}

// Role makes a custom role owned by a new school.
var Role = factory.New(roleDefinition).For("school", platformfactories.School)

// BuiltInRole makes a locked, platform-owned role with no school.
var BuiltInRole = factory.New(roleDefinition).State(func(_ *factory.Faker, role *models.Role) {
	role.Type = models.RoleTypeBuiltIn
	role.IsLocked = true
})
