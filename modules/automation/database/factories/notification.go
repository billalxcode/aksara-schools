package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/automation/models"
	platformfactories "app/modules/platform/database/factories"
)

// Notification makes an unread in-app notification for a new user and school.
var Notification = factory.New(func(fake *factory.Faker) models.Notification {
	return models.Notification{
		Type:  "test.notification",
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
}).For("school", platformfactories.School).For("user", corefactories.User)

// NotificationDelivery makes a sent in-app delivery for a new notification.
var NotificationDelivery = factory.New(func(fake *factory.Faker) models.NotificationDelivery {
	sent := fake.Now()

	return models.NotificationDelivery{
		Channel: models.ChannelInApp,
		Status:  models.DeliveryStatusSent,
		SentAt:  &sent,
	}
}).For("notification", Notification)
