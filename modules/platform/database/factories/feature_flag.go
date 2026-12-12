package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// FeatureFlag makes an enabled platform default. Tests that need a school
// override set SchoolID with an inline state.
var FeatureFlag = factory.New(func(fake *factory.Faker) models.FeatureFlag {
	return models.FeatureFlag{
		Key:            "feature_" + fake.Unique().Word(),
		Enabled:        true,
		RolloutPercent: 100,
	}
})

// Disabled turns a flag off.
func Disabled(_ *factory.Faker, flag *models.FeatureFlag) {
	flag.Enabled = false
}
