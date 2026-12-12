package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// SchoolDomain makes a unique subdomain with a school of its own.
var SchoolDomain = factory.New(func(fake *factory.Faker) models.SchoolDomain {
	return models.SchoolDomain{
		Domain: fake.Unique().Slug() + ".test",
		Type:   models.DomainTypeSubdomain,
	}
}).For("school", School)

// CustomDomain turns a domain into a customer-owned domain awaiting
// verification.
func CustomDomain(_ *factory.Faker, domain *models.SchoolDomain) {
	domain.Type = models.DomainTypeCustom
	domain.VerifiedAt = nil
}

// Verified marks a domain as verified.
func Verified(fake *factory.Faker, domain *models.SchoolDomain) {
	verified := fake.Now()
	domain.VerifiedAt = &verified
}
