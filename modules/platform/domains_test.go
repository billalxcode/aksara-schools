package platform_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

type fakeResolver struct {
	records map[string][]string
	err     error
	calls   int
}

func (f *fakeResolver) LookupTXT(_ context.Context, name string) ([]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}

	return f.records[name], nil
}

func TestAddCustomDomain(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "Sekolah.Example.COM")
	if err != nil {
		t.Fatal(err)
	}

	if domain.Domain != "sekolah.example.com" {
		t.Fatalf("domain = %q, want it lowercased", domain.Domain)
	}
	if domain.Type != platformmodels.DomainTypeCustom || domain.IsPrimary {
		t.Fatalf("domain = %+v, want a non-primary custom domain", domain)
	}
	if domain.VerifiedAt != nil {
		t.Fatalf("verified at = %v, want unverified", domain.VerifiedAt)
	}
	if domain.VerificationToken == nil || *domain.VerificationToken == "" {
		t.Fatal("the domain has no verification token")
	}
	if domain.DNSStatus == nil || *domain.DNSStatus != "pending" {
		t.Fatalf("dns status = %v, want pending", domain.DNSStatus)
	}

	for _, host := range []string{"example.com", "www.example.com", "api.example.com"} {
		if _, err := platform.AddCustomDomain(ctx, host); !isStatus(err, 422) {
			t.Errorf("AddCustomDomain(%q) error = %v, want 422", host, err)
		}
	}
}

func TestAddCustomDomainRejectsDuplicate(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.AddCustomDomain(ctxA, "sekolah.example.com"); err != nil {
		t.Fatal(err)
	}

	if _, err := platform.AddCustomDomain(ctxB, "sekolah.example.com"); !isStatus(err, 422) {
		t.Fatalf("duplicate domain error = %v, want 422", err)
	}
}

func TestVerifyDomain(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}
	resolver := &fakeResolver{records: map[string][]string{
		platform.VerificationRecord(domain.Domain): {"v=other", *domain.VerificationToken},
	}}

	verified, err := platform.VerifyDomain(ctx, domain.ID, resolver)
	if err != nil {
		t.Fatal(err)
	}

	if verified.VerifiedAt == nil {
		t.Fatal("the domain is still unverified")
	}
	if verified.DNSStatus == nil || *verified.DNSStatus != "verified" {
		t.Fatalf("dns status = %v, want verified", verified.DNSStatus)
	}

	stored, err := model.Query[platformmodels.SchoolDomain]().WhereEq("id", domain.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.VerifiedAt == nil {
		t.Fatal("the stored domain is still unverified")
	}
}

func TestVerifyDomainRejectsMissingTXT(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := platform.VerifyDomain(ctx, domain.ID, &fakeResolver{}); !isStatus(err, 422) {
		t.Fatalf("VerifyDomain() error = %v, want 422", err)
	}

	stored, err := model.Query[platformmodels.SchoolDomain]().WhereEq("id", domain.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.VerifiedAt != nil {
		t.Fatal("a missing TXT record verified the domain")
	}
	if stored.DNSStatus == nil || *stored.DNSStatus != "pending" {
		t.Fatalf("dns status = %v, want pending", stored.DNSStatus)
	}
}

func TestVerifyDomainPropagatesResolverError(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}

	down := errors.New("dns down")
	_, err = platform.VerifyDomain(ctx, domain.ID, &fakeResolver{err: down})
	if !errors.Is(err, down) {
		t.Fatalf("VerifyDomain() error = %v, want the resolver error", err)
	}

	stored, err := model.Query[platformmodels.SchoolDomain]().WhereEq("id", domain.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.VerifiedAt != nil || stored.DNSStatus == nil || *stored.DNSStatus != "pending" {
		t.Fatalf("domain = %+v, want unchanged pending", stored)
	}
}

func TestVerifyDomainIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	domain, err := platform.AddCustomDomain(ctxA, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := platform.VerifyDomain(ctxB, domain.ID, &fakeResolver{}); !isStatus(err, 404) {
		t.Fatalf("VerifyDomain() from another school error = %v, want 404", err)
	}
}

func TestVerifyDomainIsIdempotent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}
	resolver := &fakeResolver{records: map[string][]string{
		platform.VerificationRecord(domain.Domain): {*domain.VerificationToken},
	}}

	if _, err := platform.VerifyDomain(ctx, domain.ID, resolver); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.VerifyDomain(ctx, domain.ID, resolver); err != nil {
		t.Fatal(err)
	}

	if resolver.calls != 1 {
		t.Fatalf("resolver calls = %d, want the verified domain to skip lookup", resolver.calls)
	}
}

func TestRemoveDomain(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	domain, err := platform.AddCustomDomain(ctx, "sekolah.example.com")
	if err != nil {
		t.Fatal(err)
	}

	if err := platform.RemoveDomain(ctx, domain.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Query[platformmodels.SchoolDomain]().WhereEq("id", domain.ID).First(ctx); err == nil {
		t.Fatal("the domain still exists")
	}
}

func TestRemovePrimaryDomainRejected(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	primary, err := platform.AddDomain(ctx, school.ID, "demo.example.com", platformmodels.DomainTypeSubdomain)
	if err != nil {
		t.Fatal(err)
	}

	if err := platform.RemoveDomain(ctx, primary.ID); !isStatus(err, 422) {
		t.Fatalf("RemoveDomain(primary) error = %v, want 422", err)
	}
}

func TestDomainsListsOnlyContextSchool(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.AddCustomDomain(ctxA, "a.example.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.AddCustomDomain(ctxB, "b.example.com"); err != nil {
		t.Fatal(err)
	}

	domains, err := platform.Domains(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 1 || domains[0].Domain != "a.example.com" {
		t.Fatalf("domains = %+v, want only school A's domain", domains)
	}
}

func TestManageDomainsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionDomainsManage)

	if allowed, err := auth.Can(ctx, policies.ManageDomains(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageDomains(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
