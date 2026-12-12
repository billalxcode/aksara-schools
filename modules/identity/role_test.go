package identity_test

import (
	"errors"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestCustomRoleIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	role, err := identity.CreateRole(ctxA, identity.RoleInput{Name: "Koordinator"})
	if err != nil {
		t.Fatal(err)
	}
	if role.SchoolID == nil || *role.SchoolID != schoolA.ID {
		t.Fatalf("role school = %v, want %d", role.SchoolID, schoolA.ID)
	}

	scoped, err := platform.SchoolQuery[identitymodels.Role](ctxB)
	if err != nil {
		t.Fatal(err)
	}

	_, err = scoped.WhereEq("id", role.ID).First(ctxB)
	if !db.IsNotFound(err) {
		t.Fatalf("cross-school role lookup error = %v, want not found", err)
	}
}

func TestBuiltInRoleIsLocked(t *testing.T) {
	client := testkit.New(t)
	role := client.Create(identityfactories.BuiltInRole)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if err := identity.UpdateRole(ctx, &role, identity.RoleInput{Name: "Baru"}); !isStatus(err, http.StatusForbidden) {
		t.Fatalf("UpdateRole() error = %v, want 403", err)
	}
	if err := identity.DeleteRole(ctx, &role); !isStatus(err, http.StatusForbidden) {
		t.Fatalf("DeleteRole() error = %v, want 403", err)
	}
	if err := identity.SyncRolePermissions(ctx, &role, nil); !isStatus(err, http.StatusForbidden) {
		t.Fatalf("SyncRolePermissions() error = %v, want 403", err)
	}
}

func TestRoleWithMembershipCannotBeDeleted(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	role, err := identity.CreateRole(ctx, identity.RoleInput{Name: "Wali"})
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user), func(membership *identitymodels.SchoolMembership) {
		membership.RoleID = &role.ID
	})

	if err := identity.DeleteRole(ctx, role); !isStatus(err, http.StatusUnprocessableEntity) {
		t.Fatalf("DeleteRole() error = %v, want 422", err)
	}
}

func TestAssignRejectsRoleFromAnotherSchool(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)

	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.For("school", schoolA).For("user", user))
	roleB := client.Create(identityfactories.Role.For("school", schoolB))

	if err := identity.AssignRole(ctxA, &membership, roleB.ID); !isStatus(err, http.StatusNotFound) {
		t.Fatalf("AssignRole() error = %v, want 404", err)
	}
}

func TestAssignAcceptsBuiltInRole(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	role := client.Create(identityfactories.BuiltInRole)

	if err := identity.AssignRole(ctx, &membership, role.ID); err != nil {
		t.Fatal(err)
	}

	fresh, err := model.Query[identitymodels.SchoolMembership]().WhereEq("id", membership.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.RoleID == nil || *fresh.RoleID != role.ID {
		t.Fatalf("membership role = %v, want %d", fresh.RoleID, role.ID)
	}
}

func TestSyncRolePermissionsReplacesSet(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	role, err := identity.CreateRole(ctx, identity.RoleInput{Name: "Guru Khusus"})
	if err != nil {
		t.Fatal(err)
	}

	first := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = "identity.roles.view"
	})
	second := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = "identity.roles.manage"
	})

	if err := identity.SyncRolePermissions(ctx, role, []string{first.Key}); err != nil {
		t.Fatal(err)
	}
	if err := identity.SyncRolePermissions(ctx, role, []string{second.Key}); err != nil {
		t.Fatal(err)
	}

	links, err := model.Query[identitymodels.RolePermission]().WhereEq("role_id", role.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].PermissionID != second.ID {
		t.Fatalf("role permissions = %+v, want only permission %d", links, second.ID)
	}
}

func TestSyncRolePermissionsRejectsUnknownKey(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	role, err := identity.CreateRole(ctx, identity.RoleInput{Name: "Guru Khusus"})
	if err != nil {
		t.Fatal(err)
	}

	if err := identity.SyncRolePermissions(ctx, role, []string{"unknown.permission.key"}); !isStatus(err, http.StatusUnprocessableEntity) {
		t.Fatalf("SyncRolePermissions() error = %v, want 422", err)
	}
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}

func TestRoleKeysAreUniquePerScope(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)

	builtIn := identitymodels.Role{Key: "shared-key", Name: "Bawaan", Type: identitymodels.RoleTypeBuiltIn, IsLocked: true}
	if err := model.Create(client.Context(), &builtIn); err != nil {
		t.Fatal(err)
	}
	duplicateBuiltIn := identitymodels.Role{Key: "shared-key", Name: "Duplikat", Type: identitymodels.RoleTypeBuiltIn, IsLocked: true}
	if err := model.Create(client.Context(), &duplicateBuiltIn); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate built-in key error = %v, want a unique violation", err)
	}

	customA := identitymodels.Role{SchoolID: &schoolA.ID, Key: "shared-key", Name: "Custom A", Type: identitymodels.RoleTypeCustom}
	if err := model.Create(client.Context(), &customA); err != nil {
		t.Fatal(err)
	}
	customB := identitymodels.Role{SchoolID: &schoolB.ID, Key: "shared-key", Name: "Custom B", Type: identitymodels.RoleTypeCustom}
	if err := model.Create(client.Context(), &customB); err != nil {
		t.Fatalf("the same key in another school was rejected: %v", err)
	}
	duplicateCustom := identitymodels.Role{SchoolID: &schoolA.ID, Key: "shared-key", Name: "Duplikat", Type: identitymodels.RoleTypeCustom}
	if err := model.Create(client.Context(), &duplicateCustom); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate custom key error = %v, want a unique violation", err)
	}
}

func TestPermissionKeysAreGloballyUnique(t *testing.T) {
	client := testkit.New(t)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = "identity.roles.view"
	})

	duplicate := identitymodels.Permission{Key: permission.Key, Area: "users", Description: "Duplikat"}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate permission key error = %v, want a unique violation", err)
	}
}
