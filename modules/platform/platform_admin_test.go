package platform_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/identity"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestPlatformAdminContext(t *testing.T) {
	admin := &platformmodels.PlatformAdmin{ID: 1, Role: platformmodels.PlatformRoleSupport}
	ctx := platform.WithPlatformAdmin(context.Background(), admin)

	got, ok := platform.PlatformAdminFrom(ctx)
	if !ok || got != admin {
		t.Fatalf("PlatformAdminFrom() = (%v, %v), want the attached admin", got, ok)
	}
	if !platform.IsPlatformAdmin(ctx) {
		t.Fatal("IsPlatformAdmin() = false, want true")
	}
	if !platform.HasPlatformRole(ctx, platformmodels.PlatformRoleSupport) {
		t.Fatal("HasPlatformRole(support) = false, want true")
	}
	if platform.HasPlatformRole(ctx, platformmodels.PlatformRoleAdmin) {
		t.Fatal("HasPlatformRole(admin) = true, want false")
	}

	if _, ok := platform.PlatformAdminFrom(context.Background()); ok {
		t.Fatal("PlatformAdminFrom() reported an admin on an empty context")
	}
}

func TestRequirePlatformAdminAllowsActiveAdmin(t *testing.T) {
	client := testkit.New(t)
	admin := client.Create(platformfactories.PlatformAdmin)
	user := platformUser(t, client, admin.UserID)
	ctx := auth.WithUser(client.Context(), &user)

	var got *platformmodels.PlatformAdmin
	response := (platform.RequirePlatformAdmin{}).Handle(platformRequest(ctx), func(r *web.Request) *web.Response {
		got, _ = platform.PlatformAdminFrom(r)

		return web.NoContent()
	})

	if status(response) != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", status(response))
	}
	if got == nil || got.ID != admin.ID {
		t.Fatalf("context admin = %+v, want %d", got, admin.ID)
	}
}

func TestRequirePlatformAdminDeniesGuest(t *testing.T) {
	client := testkit.New(t)
	// A web request always has the session guard; a nil user is a guest.
	var guest *appmodels.User
	ctx := auth.WithUser(client.Context(), guest)

	response := (platform.RequirePlatformAdmin{}).Handle(platformRequest(ctx), func(*web.Request) *web.Response {
		return web.NoContent()
	})

	if status(response) != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", status(response))
	}
}

func TestRequirePlatformAdminDeniesSchoolMember(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	response := (platform.RequirePlatformAdmin{}).Handle(platformRequest(ctx), func(*web.Request) *web.Response {
		return web.NoContent()
	})

	if status(response) != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status(response))
	}
}

func TestRequirePlatformAdminDeniesInactiveAdmin(t *testing.T) {
	client := testkit.New(t)
	admin := client.Create(platformfactories.PlatformAdmin.State(platformfactories.Inactive))
	user := platformUser(t, client, admin.UserID)
	ctx := auth.WithUser(client.Context(), &user)

	response := (platform.RequirePlatformAdmin{}).Handle(platformRequest(ctx), func(*web.Request) *web.Response {
		return web.NoContent()
	})

	if status(response) != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", status(response))
	}
}

func TestRequirePlatformAdminChecksRole(t *testing.T) {
	client := testkit.New(t)
	admin := client.Create(platformfactories.PlatformAdmin.State(platformfactories.SupportAdmin))
	user := platformUser(t, client, admin.UserID)
	ctx := auth.WithUser(client.Context(), &user)

	adminGate := (platform.RequirePlatformAdmin{Roles: []platformmodels.PlatformRole{platformmodels.PlatformRoleAdmin}}).
		Handle(platformRequest(ctx), func(*web.Request) *web.Response { return web.NoContent() })
	if status(adminGate) != http.StatusForbidden {
		t.Fatalf("admin gate status = %d, want 403 for a support admin", status(adminGate))
	}

	supportGate := (platform.RequirePlatformAdmin{Roles: []platformmodels.PlatformRole{platformmodels.PlatformRoleSupport}}).
		Handle(platformRequest(ctx), func(*web.Request) *web.Response { return web.NoContent() })
	if status(supportGate) != http.StatusNoContent {
		t.Fatalf("support gate status = %d, want 204", status(supportGate))
	}
}

func TestPlatformAdminHasNoTenantAccess(t *testing.T) {
	client := testkit.New(t)
	admin := client.Create(platformfactories.PlatformAdmin)
	user := platformUser(t, client, admin.UserID)
	school := client.Create(platformfactories.School)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &school), &user)

	response := (identity.RequireMembership{}).Handle(platformRequest(ctx), func(*web.Request) *web.Response {
		return web.NoContent()
	})

	if status(response) != http.StatusForbidden {
		t.Fatalf("tenant gate status = %d, want 403 without a membership", status(response))
	}
}

func TestPlatformAdminRowIsUniquePerUser(t *testing.T) {
	client := testkit.New(t)
	admin := client.Create(platformfactories.PlatformAdmin)

	duplicate := platformmodels.PlatformAdmin{UserID: admin.UserID, Role: platformmodels.PlatformRoleSupport, IsActive: true}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate platform admin error = %v, want a unique violation", err)
	}
}

func platformRequest(ctx context.Context) *web.Request {
	return web.NewRequest(httptest.NewRequest(http.MethodGet, "https://admin.example.com/platform", nil)).
		WithContext(ctx)
}

func platformUser(t *testing.T, client interface {
	Context() context.Context
}, id int64) appmodels.User {
	t.Helper()

	user, err := model.Query[appmodels.User]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}
