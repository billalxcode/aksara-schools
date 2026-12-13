package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// SecurityEvent makes a recorded event for a new school.
var SecurityEvent = factory.New(func(fake *factory.Faker) models.SecurityEvent {
	return models.SecurityEvent{
		EventType: "auth.login_failed",
		IPAddress: new("127.0.0.1"),
		Detail:    new(db.NewJSON[any](map[string]any{"reason": "password"})),
		CreatedAt: fake.Now(),
	}
}).For("school", School)
