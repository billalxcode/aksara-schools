package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// SchoolModule makes an enabled module for a new school.
var SchoolModule = factory.New(func(fake *factory.Faker) models.SchoolModule {
	return models.SchoolModule{
		ModuleKey: "module_" + fake.Unique().Word(),
		Status:    models.ModuleStatusEnabled,
	}
}).For("school", School)
