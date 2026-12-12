package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/modules/platform/models"
)

// Plan makes an active monthly plan with per-seat prices.
var Plan = factory.New(func(fake *factory.Faker) models.Plan {
	return models.Plan{
		Code:            fake.Unique().Slug(),
		Name:            fake.Company(),
		PricePerStudent: numeric.FromInt(int64(fake.Number(1, 50) * 1000)),
		PricePerTeacher: numeric.FromInt(int64(fake.Number(1, 50) * 1000)),
		PricePerStaff:   numeric.FromInt(int64(fake.Number(1, 50) * 1000)),
		Currency:        "IDR",
		BillingPeriod:   models.BillingPeriodMonthly,
		Status:          models.PlanStatusActive,
	}
})
