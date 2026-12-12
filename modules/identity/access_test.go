package identity_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/identity/permissions"
	"app/modules/identity/policies"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

type member struct {
	school     platformmodels.School
	user       appmodels.User
	membership identitymodels.SchoolMembership
}

func newMember(t *testing.T, client *laraveltest.Client) member {
	t.Helper()

	school := client.Create(platformfactories.School)
	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.
		For("school", school).
		For("user", user))

	return member{school: school, user: user, membership: membership}
}

// grant creates a role for the member's school holding key and assigns it in
// memory, which is what the access helpers read.
func grant(t *testing.T, client *laraveltest.Client, m *member, key string) identitymodels.Role {
	t.Helper()

	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", m.school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	m.membership.RoleID = &role.ID

	return role
}

func TestPermissionCatalogIsValid(t *testing.T) {
	format := regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){2,}$`)
	seen := map[string]bool{}

	for _, permission := range permissions.All {
		if !format.MatchString(permission.Key) {
			t.Errorf("permission key %q does not follow <module>.<resource>.<action>", permission.Key)
		}
		if seen[permission.Key] {
			t.Errorf("permission key %q is declared twice", permission.Key)
		}
		seen[permission.Key] = true

		if permission.Area == "" || permission.Description == "" {
			t.Errorf("permission %q is missing its area or description", permission.Key)
		}
	}
}

func TestPermissionSeederIsIdempotent(t *testing.T) {
	client := testkit.New(t)

	client.Seed("identity:permissions")
	first, err := model.Query[identitymodels.Permission]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Seed("identity:permissions")
	second, err := model.Query[identitymodels.Permission]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if first != len(permissions.All) || second != first {
		t.Fatalf("permission counts = %d then %d, want %d both times", first, second, len(permissions.All))
	}
}

func TestBuiltInRolesSeederIsIdempotent(t *testing.T) {
	client := testkit.New(t)

	client.Seed("identity:roles")
	first, err := model.Query[identitymodels.Role]().WhereNull("school_id").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Seed("identity:roles")
	second, err := model.Query[identitymodels.Role]().WhereNull("school_id").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if first == 0 || first != second {
		t.Fatalf("built-in role counts = %d then %d, want a non-zero, stable count", first, second)
	}
}

func TestPermitsAllowsAssignedPermission(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	grant(t, client, &m, "identity.roles.view")

	ctx := identity.WithMembership(client.Context(), &m.membership)

	allowed, err := identity.Permits(ctx, "identity.roles.view")
	if err != nil || !allowed {
		t.Fatalf("Permits() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func TestPermitsDeniesWithoutRole(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)

	ctx := identity.WithMembership(client.Context(), &m.membership)

	allowed, err := identity.Permits(ctx, "identity.roles.view")
	if err != nil || allowed {
		t.Fatalf("Permits() = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestPermitsDeniesUnknownPermission(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	grant(t, client, &m, "identity.roles.view")

	ctx := identity.WithMembership(client.Context(), &m.membership)

	allowed, err := identity.Permits(ctx, "identity.roles.manage")
	if err != nil || allowed {
		t.Fatalf("Permits() = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestPermitsDeniesInactiveMembership(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	grant(t, client, &m, "identity.roles.view")
	m.membership.Status = "inactive"

	ctx := identity.WithMembership(client.Context(), &m.membership)

	allowed, err := identity.Permits(ctx, "identity.roles.view")
	if err != nil || allowed {
		t.Fatalf("Permits() = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestPermitsIsolatesSchools(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)

	other := newMember(t, client)
	grant(t, client, &other, "identity.roles.view")

	ctx := identity.WithMembership(client.Context(), &m.membership)

	allowed, err := identity.Permits(ctx, "identity.roles.view")
	if err != nil || allowed {
		t.Fatalf("Permits() = (%v, %v), want (false, nil) for a permission held by another school", allowed, err)
	}
}

func TestAuthorizeDeniesWithoutPermission(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)

	ctx := identity.WithMembership(client.Context(), &m.membership)

	if err := identity.Authorize(ctx, "identity.roles.view"); err == nil {
		t.Fatal("Authorize() allowed a member without the permission")
	}
}

func TestAbilityUsesPermission(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)

	ctx := auth.WithUser(identity.WithMembership(client.Context(), &m.membership), &m.user)
	if allowed, err := auth.Can(ctx, policies.ViewRoles()); err != nil || allowed {
		t.Fatalf("Can() = (%v, %v), want (false, nil)", allowed, err)
	}

	grant(t, client, &m, "identity.roles.view")
	ctx = auth.WithUser(identity.WithMembership(client.Context(), &m.membership), &m.user)

	if allowed, err := auth.Can(ctx, policies.ViewRoles()); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func TestPermissionMiddlewareAllowsAndDenies(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)

	handle := func() int {
		request := web.NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)).
			WithContext(identity.WithMembership(client.Context(), &m.membership))

		return status((identity.Permission{Key: "identity.roles.view"}).Handle(request, func(*web.Request) *web.Response {
			return web.NoContent()
		}))
	}

	if got := handle(); got != http.StatusForbidden {
		t.Fatalf("without the permission status = %d, want 403", got)
	}

	grant(t, client, &m, "identity.roles.view")

	if got := handle(); got != http.StatusNoContent {
		t.Fatalf("with the permission status = %d, want 204", got)
	}
}

func status(response *web.Response) int {
	if response.Status == 0 {
		return http.StatusOK
	}

	return response.Status
}
