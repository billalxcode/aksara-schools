package factories

import (
	"go.laravel.com/factory"

	"app/modules/automation/models"
	platformfactories "app/modules/platform/database/factories"
)

// SearchDocument makes an indexed document for a new school.
var SearchDocument = factory.New(func(fake *factory.Faker) models.SearchDocument {
	return models.SearchDocument{
		EntityType: "student",
		EntityID:   fake.Unique().Alphanumeric(8),
		Title:      fake.Sentence(),
		Content:    fake.Paragraph(),
	}
}).For("school", platformfactories.School)
