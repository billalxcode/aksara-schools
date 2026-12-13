package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/identity/models"
	platformfactories "app/modules/platform/database/factories"
)

// APIToken makes a token row with a unique hash for a new school and user.
var APIToken = factory.New(func(fake *factory.Faker) models.APIToken {
	return models.APIToken{
		Name:      "Integrasi " + fake.Word(),
		TokenHash: fake.Unique().Alphanumeric(64),
	}
}).For("school", platformfactories.School).For("user", corefactories.User)
