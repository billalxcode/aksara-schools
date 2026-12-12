package feature_test

import (
	"strconv"
	"testing"

	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestTenantHostResolvesSchool(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("school.name", tenant.school.Name).
		AssertProp("school.slug", tenant.school.Slug)
}

func TestPlatformHostHasNoTenant(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.Get("https://example.com/account/school").AssertNotFound()
}

func TestUnknownHostRejected(t *testing.T) {
	client := testkit.New(t)

	client.Get("https://evil.test/account/school").AssertStatus(400)
}

func TestUnknownSubdomainNotFound(t *testing.T) {
	client := testkit.New(t)

	client.Get("https://missing.example.com/account/school").AssertNotFound()
}

func TestSuspendedSchoolUnavailable(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Status = "suspended"
	})
	addDomain(t, client, school, "suspended.example.com")

	client.Get("https://suspended.example.com/account/school").AssertForbidden()
}

func TestCustomDomainRequiresVerification(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	addDomain(t, client, school, "sekolah.sch.id", func(domain *platformmodels.SchoolDomain) {
		domain.Type = platformmodels.DomainTypeCustom
		domain.VerifiedAt = nil
	})

	client.Get("https://sekolah.sch.id/account/school").AssertNotFound()
}

func TestAPIHeaderConflictRejected(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")
	other := client.Create(platformfactories.School)

	client.WithHeader("X-School-ID", strconv.FormatInt(other.ID, 10)).
		Get("https://demo.example.com/account/school").
		AssertConflict()
}

func TestHeaderCannotOverrideWebTenant(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	other := newTenant(t, client, "lain.example.com")

	client.ActingAs(&tenant.user).
		WithHeader("X-School-ID", strconv.FormatInt(other.school.ID, 10)).
		Get("https://demo.example.com/account/school").
		AssertConflict()

	client.WithHeader("X-School-ID", strconv.FormatInt(tenant.school.ID, 10)).
		Get("https://example.com/account/school").
		AssertNotFound()
}
