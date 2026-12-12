package identity_test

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
	testkit "app/tests"
)

func TestMemberReachesProbe(t *testing.T) {
	client := testkit.New(t)
	tenant := newProbeTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("school.name", tenant.school.Name).
		AssertProp("membership.status", string(identitymodels.MembershipStatusActive))
}

func TestNonMemberForbidden(t *testing.T) {
	client := testkit.New(t)
	newProbeTenant(t, client, "demo.example.com")
	outsider := client.Create(corefactories.User)

	client.ActingAs(&outsider).
		Get("https://demo.example.com/account/school").
		AssertForbidden()
}

func TestInactiveMembershipForbidden(t *testing.T) {
	client := testkit.New(t)
	tenant := newProbeTenant(t, client, "demo.example.com", func(membership *identitymodels.SchoolMembership) {
		membership.Status = "inactive"
	})

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertForbidden()
}

func TestOtherSchoolMembershipForbidden(t *testing.T) {
	client := testkit.New(t)
	member := newProbeTenant(t, client, "satu.example.com")
	newProbeTenant(t, client, "dua.example.com")

	client.ActingAs(&member.user).
		Get("https://dua.example.com/account/school").
		AssertForbidden()
}

func TestGuestUnauthorized(t *testing.T) {
	client := testkit.New(t)
	newProbeTenant(t, client, "demo.example.com")

	client.WithoutRedirects().Get("https://demo.example.com/account/school").AssertRedirect("/login")
}

type probeTenant struct {
	school     platformmodels.School
	user       appmodels.User
	membership identitymodels.SchoolMembership
}

func newProbeTenant(t *testing.T, client *laraveltest.Client, host string, states ...func(*identitymodels.SchoolMembership)) probeTenant {
	t.Helper()

	school := client.Create(platformfactories.School)
	verified := time.Now().UTC()
	client.Create(platformfactories.SchoolDomain.For("school", school), func(domain *platformmodels.SchoolDomain) {
		domain.Domain = host
		domain.Type = platformmodels.DomainTypeSubdomain
		domain.VerifiedAt = &verified
	})

	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.
		For("school", school).
		For("user", user), states...)

	return probeTenant{school: school, user: user, membership: membership}
}
