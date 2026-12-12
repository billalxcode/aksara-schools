package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// SchoolSubscription makes an active subscription with its own school and
// plan. Tests that care about the snapshot set it with a state.
var SchoolSubscription = factory.New(func(fake *factory.Faker) models.SchoolSubscription {
	return models.SchoolSubscription{
		Status:   models.SubscriptionStatusActive,
		StartsAt: fake.Now(),
		PriceSnapshot: db.NewJSON(models.BillingSnapshot{
			PlanCode:      "test",
			Currency:      "IDR",
			BillingPeriod: models.BillingPeriodMonthly,
		}),
	}
}).For("school", School).For("plan", Plan)
