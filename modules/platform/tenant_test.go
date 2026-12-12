package platform_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/modules/platform/models"
	testkit "app/tests"
)

func TestWithSchoolIDRejectsInactive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *models.School) {
		school.Status = "suspended"
	})

	if _, err := platform.WithSchoolID(client.Context(), school.ID); !errors.Is(err, platform.ErrTenantUnavailable) {
		t.Fatalf("WithSchoolID() error = %v, want ErrTenantUnavailable", err)
	}
}

func TestWithSchoolIDLoadsActiveSchool(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)

	ctx, err := platform.WithSchoolID(client.Context(), school.ID)
	if err != nil {
		t.Fatal(err)
	}

	got, ok := platform.SchoolFrom(ctx)
	if !ok || got.ID != school.ID {
		t.Fatalf("SchoolFrom() = (%v, %v), want school %d", got, ok, school.ID)
	}
}

func TestCreateSchoolCreatesSubdomain(t *testing.T) {
	client := testkit.New(t)

	school, err := platform.CreateSchool(client.Context(), platform.CreateSchoolInput{
		Name: "SMA Negeri 1",
		Slug: "sman-1",
		Type: models.SchoolTypeSMA,
	})
	if err != nil {
		t.Fatal(err)
	}

	if school.ID == 0 || school.Status != models.SchoolStatusActive {
		t.Fatalf("CreateSchool() = %+v, want an active school with an ID", school)
	}

	domain, err := model.Query[models.SchoolDomain]().
		WhereEq("school_id", school.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if domain.Domain != "sman-1.example.com" || domain.Type != models.DomainTypeSubdomain {
		t.Fatalf("primary domain = %+v, want sman-1.example.com subdomain", domain)
	}
	if !domain.IsPrimary || domain.VerifiedAt == nil {
		t.Fatalf("primary domain = %+v, want primary and verified", domain)
	}
}

func TestAddDomainRejectsDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)

	domain, err := platform.AddDomain(client.Context(), school.ID, "Shared.Example.COM", models.DomainTypeSubdomain)
	if err != nil {
		t.Fatal(err)
	}
	if domain.Domain != "shared.example.com" {
		t.Fatalf("domain = %q, want it normalized to %q", domain.Domain, "shared.example.com")
	}

	_, err = platform.AddDomain(client.Context(), school.ID, "shared.example.com", models.DomainTypeSubdomain)
	if !isStatus(err, http.StatusUnprocessableEntity) {
		t.Fatalf("duplicate AddDomain() error = %v, want 422", err)
	}

	_, err = platform.AddDomain(client.Context(), other.ID, "shared.example.com", models.DomainTypeSubdomain)
	if !isStatus(err, http.StatusUnprocessableEntity) {
		t.Fatalf("cross-school AddDomain() error = %v, want 422", err)
	}
}

func TestSchoolSlugIsGloballyUnique(t *testing.T) {
	client := testkit.New(t)
	first := client.Create(platformfactories.School)

	second := models.School{
		Name:       "Sekolah Lain",
		Slug:       first.Slug,
		SchoolType: models.SchoolTypeSMP,
		Status:     models.SchoolStatusActive,
		Timezone:   "Asia/Jakarta",
		Locale:     "id",
	}

	if err := model.Create(client.Context(), &second); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate slug error = %v, want a unique violation", err)
	}
}

func TestSchoolTypeIsConstrained(t *testing.T) {
	client := testkit.New(t)

	school := models.School{
		Name:       "Sekolah Tidak Valid",
		Slug:       "sekolah-tidak-valid",
		SchoolType: "universitas",
		Status:     models.SchoolStatusActive,
		Timezone:   "Asia/Jakarta",
		Locale:     "id",
	}

	if err := model.Create(client.Context(), &school); err == nil {
		t.Fatal("an unknown school type was accepted")
	}
}

func TestAddDomainLeavesCustomDomainUnverified(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)

	domain, err := platform.AddDomain(client.Context(), school.ID, "sekolah.sch.id", models.DomainTypeCustom)
	if err != nil {
		t.Fatal(err)
	}

	if domain.Type != models.DomainTypeCustom || domain.VerifiedAt != nil {
		t.Fatalf("custom domain = %+v, want unverified custom domain", domain)
	}
	if !domain.IsPrimary {
		t.Fatalf("first domain = %+v, want it to be primary", domain)
	}
}

func TestScopeSchoolAddsPredicate(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)

	membershipA := client.Create(identityfactories.SchoolMembership.
		For("school", schoolA).
		For("user", client.Create(corefactories.User)))
	membershipB := client.Create(identityfactories.SchoolMembership.
		For("school", schoolB).
		For("user", client.Create(corefactories.User)))

	ctx := platform.WithSchool(client.Context(), &schoolA)

	builder, err := platform.SchoolQuery[identitymodels.SchoolMembership](ctx)
	if err != nil {
		t.Fatal(err)
	}

	got, err := builder.WhereEq("id", membershipA.ID).First(ctx)
	if err != nil || got.ID != membershipA.ID {
		t.Fatalf("scoped lookup = (%+v, %v), want membership %d", got, err, membershipA.ID)
	}

	_, err = builder.WhereEq("id", membershipB.ID).First(ctx)
	if !db.IsNotFound(err) {
		t.Fatalf("cross-school lookup error = %v, want a not-found error", err)
	}
}

func TestResolveAPITenant(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)

	hostContext := platform.WithSchool(client.Context(), &schoolA)

	cases := []struct {
		name   string
		ctx    context.Context
		header string
		status int
		wantID int64
	}{
		{
			name:   "header required",
			ctx:    client.Context(),
			status: http.StatusBadRequest,
		},
		{
			name:   "invalid header",
			ctx:    client.Context(),
			header: "abc",
			status: http.StatusBadRequest,
		},
		{
			name:   "unknown school",
			ctx:    client.Context(),
			header: "999999",
			status: http.StatusNotFound,
		},
		{
			name:   "header resolves school",
			ctx:    client.Context(),
			header: strconv.FormatInt(schoolA.ID, 10),
			status: http.StatusNoContent,
			wantID: schoolA.ID,
		},
		{
			name:   "host school resolves without header",
			ctx:    hostContext,
			status: http.StatusNoContent,
			wantID: schoolA.ID,
		},
		{
			name:   "header may repeat the host school",
			ctx:    hostContext,
			header: strconv.FormatInt(schoolA.ID, 10),
			status: http.StatusNoContent,
			wantID: schoolA.ID,
		},
		{
			name:   "header cannot conflict with the host school",
			ctx:    hostContext,
			header: strconv.FormatInt(schoolB.ID, 10),
			status: http.StatusConflict,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := web.NewRequest(httptest.NewRequest(http.MethodGet, "https://example.com/api/ping", nil)).
				WithContext(tc.ctx)
			if tc.header != "" {
				request.Header.Set(platform.HeaderSchoolID, tc.header)
			}

			var got *models.School
			response := (platform.ResolveAPITenant{}).Handle(request, func(r *web.Request) *web.Response {
				got, _ = platform.SchoolFrom(r)

				return web.NoContent()
			})

			if status(response) != tc.status {
				t.Fatalf("status = %d, want %d", status(response), tc.status)
			}
			if tc.wantID != 0 && (got == nil || got.ID != tc.wantID) {
				t.Fatalf("resolved school = %+v, want %d", got, tc.wantID)
			}
		})
	}
}

func TestResolveTenantIgnoresBodySchoolID(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	addVerifiedDomain(t, client, school, "demo.example.com")

	request := web.NewRequest(httptest.NewRequest(http.MethodPost, "https://demo.example.com/account/school",
		strings.NewReader("school_id="+strconv.FormatInt(other.ID, 10)))).
		WithContext(client.Context())
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var got *models.School
	response := (platform.ResolveTenant{}).Handle(request, func(r *web.Request) *web.Response {
		got, _ = platform.SchoolFrom(r)

		return web.NoContent()
	})

	if status(response) != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", status(response))
	}
	if got == nil || got.ID != school.ID {
		t.Fatalf("resolved school = %+v, want %d from the host", got, school.ID)
	}
}

func addVerifiedDomain(t *testing.T, client *laraveltest.Client, school models.School, host string) {
	t.Helper()

	verified := time.Now().UTC()
	client.Create(platformfactories.SchoolDomain.For("school", school), func(domain *models.SchoolDomain) {
		domain.Domain = host
		domain.Type = models.DomainTypeSubdomain
		domain.VerifiedAt = &verified
	})
}

func status(response *web.Response) int {
	if response.Status == 0 {
		return http.StatusOK
	}

	return response.Status
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
