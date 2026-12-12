package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// AuditLog makes a recorded audit row for a new school.
var AuditLog = factory.New(func(fake *factory.Faker) models.AuditLog {
	before := map[string]any{"name": "Lama"}
	after := map[string]any{"name": "Baru"}

	return models.AuditLog{
		ActorType:     "user",
		Action:        "test.entity.updated",
		EntityType:    new("test"),
		EntityID:      new("1"),
		Before:        new(db.NewJSON[any](before)),
		After:         new(db.NewJSON[any](after)),
		ChangedFields: new(db.NewJSON([]string{"name"})),
		Source:        "system",
		CreatedAt:     fake.Now(),
	}
}).For("school", School)
