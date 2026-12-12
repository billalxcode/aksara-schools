package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// School makes an active school with a unique slug.
var School = factory.New(func(fake *factory.Faker) models.School {
	return models.School{
		Name:       fake.Company(),
		Slug:       fake.Unique().Slug(),
		SchoolType: models.SchoolTypeSMA,
		Status:     models.SchoolStatusActive,
		Timezone:   "Asia/Jakarta",
		Locale:     "id",
	}
})
