package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"
	appmodels "app/models"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
)

type tenant struct {
	school     platformmodels.School
	user       appmodels.User
	membership identitymodels.SchoolMembership
}

// newTenant creates an active school reachable at host with one active member.
func newTenant(t *testing.T, client *laraveltest.Client, host string) tenant {
	t.Helper()

	school := client.Create(platformfactories.School)
	addDomain(t, client, school, host)

	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.
		For("school", school).
		For("user", user))

	return tenant{school: school, user: user, membership: membership}
}

// addDomain attaches a verified subdomain to school, applying states after the
// defaults so callers can make it a custom or unverified domain.
func addDomain(t *testing.T, client *laraveltest.Client, school platformmodels.School, host string, states ...func(*platformmodels.SchoolDomain)) platformmodels.SchoolDomain {
	t.Helper()

	verified := time.Now().UTC()

	return client.Create(platformfactories.SchoolDomain.For("school", school), append([]func(*platformmodels.SchoolDomain){
		func(domain *platformmodels.SchoolDomain) {
			domain.Domain = host
			domain.Type = platformmodels.DomainTypeSubdomain
			domain.VerifiedAt = &verified
		},
	}, states...)...)
}
