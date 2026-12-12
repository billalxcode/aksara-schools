package factories

import (
	"go.laravel.com/factory"

	"app/modules/identity/models"
)

// Permission makes a unique permission key.
var Permission = factory.New(func(fake *factory.Faker) models.Permission {
	return models.Permission{
		Key:         "test." + fake.Unique().Slug() + ".view",
		Area:        "users",
		Description: fake.Sentence(),
	}
})
