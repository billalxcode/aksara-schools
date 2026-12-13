package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/communication/models"
)

// ConversationMember adds a new user to a new conversation.
var ConversationMember = factory.New(func(fake *factory.Faker) models.ConversationMember {
	return models.ConversationMember{JoinedAt: fake.Now()}
}).For("conversation", Conversation).For("user", corefactories.User)
