package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// SchoolBranding makes a default-themed branding row for a new school.
var SchoolBranding = factory.New(func(fake *factory.Faker) models.SchoolBranding {
	return models.SchoolBranding{
		DisplayName: new(fake.Words(2)),
		Theme:       "default",
	}
}).For("school", School)
