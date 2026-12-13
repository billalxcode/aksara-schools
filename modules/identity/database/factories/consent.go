package factories

import (
	"go.laravel.com/factory"

	"app/modules/identity/models"
	platformfactories "app/modules/platform/database/factories"
)

// Consent makes an active photo publication consent for a new school.
var Consent = factory.New(func(fake *factory.Faker) models.Consent {
	return models.Consent{
		SubjectType: "student",
		SubjectID:   fake.Unique().Alphanumeric(8),
		Purpose:     "photo_publication",
		GrantedAt:   fake.Now(),
	}
}).For("school", platformfactories.School)
