package factories

import (
	"go.laravel.com/factory"

	corefactories "app/database/factories"
	"app/modules/identity/models"
	platformfactories "app/modules/platform/database/factories"
)

// SchoolMembership makes an active membership with its own user and school.
var SchoolMembership = factory.New(func(fake *factory.Faker) models.SchoolMembership {
	joined := fake.Now()

	return models.SchoolMembership{
		Status:   models.MembershipStatusActive,
		JoinedAt: &joined,
	}
}).For("school", platformfactories.School).For("user", corefactories.User)

// Inactive turns a membership into a non-active membership.
func Inactive(_ *factory.Faker, membership *models.SchoolMembership) {
	membership.Status = "inactive"
}
