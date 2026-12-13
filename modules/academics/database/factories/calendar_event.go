package factories

import (
	"time"

	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/academics/models"
	platformfactories "app/modules/platform/database/factories"
)

// CalendarEvent makes a school event for a new school and creator.
var CalendarEvent = factory.New(func(fake *factory.Faker) models.CalendarEvent {
	start := fake.Now()
	end := start.Add(2 * time.Hour)

	return models.CalendarEvent{
		Title:      fake.Sentence(),
		Type:       "event",
		StartsAt:   start,
		EndsAt:     end,
		Visibility: models.EventVisibilitySchool,
	}
}).For("school", platformfactories.School).For("creator", corefactories.User)
