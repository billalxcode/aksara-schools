package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/communication/models"
	platformfactories "app/modules/platform/database/factories"
)

// Announcement makes a draft announcement for a new school and author.
var Announcement = factory.New(func(fake *factory.Faker) models.Announcement {
	return models.Announcement{
		Title:  fake.Sentence(),
		Body:   fake.Paragraph(),
		Status: models.AnnouncementStatusDraft,
	}
}).For("school", platformfactories.School).For("author", corefactories.User)
