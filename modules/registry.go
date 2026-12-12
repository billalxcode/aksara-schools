package modules

import (
	laravel "go.laravel.com"

	"app/modules/academics"
	"app/modules/automation"
	"app/modules/communication"
	"app/modules/documents"
	"app/modules/finance"
	"app/modules/identity"
	"app/modules/learning"
	"app/modules/moduleapi"
	"app/modules/operations"
	"app/modules/people"
	"app/modules/platform"
	"app/modules/scheduling"
	"app/modules/wellbeing"
)

var Registry = moduleapi.NewRegistry(
	platform.New(),
	identity.New(),
	documents.New(),
	academics.New(),
	people.New(),
	scheduling.New(),
	learning.New(),
	finance.New(),
	communication.New(),
	operations.New(),
	wellbeing.New(),
	automation.New(),
)

var All = []laravel.Package{Registry}
