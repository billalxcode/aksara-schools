package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/communication/models"
)

// Message makes a message from a new user in a new conversation.
var Message = factory.New(func(fake *factory.Faker) models.Message {
	return models.Message{Body: fake.Sentence()}
}).For("conversation", Conversation).For("sender", corefactories.User)
