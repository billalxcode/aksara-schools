package factories

import (
	"go.laravel.com/factory"

	"app/modules/communication/models"
	platformfactories "app/modules/platform/database/factories"
)

// Conversation makes a group conversation for a new school.
var Conversation = factory.New(func(fake *factory.Faker) models.Conversation {
	return models.Conversation{
		Type:  models.ConversationTypeGroup,
		Title: new(fake.Words(2)),
	}
}).For("school", platformfactories.School)
