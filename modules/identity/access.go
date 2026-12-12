package identity

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	appmodels "app/models"
	"app/modules/identity/models"
)

// memberRoleKey identifies one role lookup for a membership.
type memberRoleKey struct {
	MembershipID int64
	RoleID       int64
}

// roleOf loads a membership's role and rejects a custom role from another
// school. It is memoized per request.
var roleOf = laravel.OnceFor(func(ctx context.Context, key memberRoleKey) (*models.Role, error) {
	role, err := model.Query[models.Role]().WhereEq("id", key.RoleID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	membership, ok := MembershipFrom(ctx)
	if !ok || (role.SchoolID != nil && *role.SchoolID != membership.SchoolID) {
		return nil, nil
	}

	return &role, nil
})

// memberRole returns the active member's role, or nil when there is none.
func memberRole(ctx context.Context) (*models.Role, error) {
	membership, ok := MembershipFrom(ctx)
	if !ok || membership.Status != models.MembershipStatusActive || membership.RoleID == nil {
		return nil, nil
	}

	return roleOf(ctx, memberRoleKey{MembershipID: membership.ID, RoleID: *membership.RoleID})
}

// permissionCheck is the memoized unit of a permission decision.
type permissionCheck struct {
	MembershipID int64
	RoleID       int64
	Permission   string
}

// permitted memoizes one decision per request so middleware and handlers share
// a single query.
var permitted = laravel.OnceFor(func(ctx context.Context, check permissionCheck) (bool, error) {
	permission, err := model.Query[models.Permission]().WhereEq("key", check.Permission).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}

		return false, err
	}

	return model.Query[models.RolePermission]().
		WhereEq("role_id", check.RoleID).
		WhereEq("permission_id", permission.ID).
		Exists(ctx)
})

// Permits reports whether the active member in ctx holds permission. It never
// reads a role or school from request input, and denies by default.
func Permits(ctx context.Context, permission string) (bool, error) {
	permission = strings.TrimSpace(permission)
	if permission == "" {
		return false, nil
	}

	role, err := memberRole(ctx)
	if err != nil || role == nil {
		return false, err
	}
	membership, ok := MembershipFrom(ctx)
	if !ok {
		return false, nil
	}

	return permitted(ctx, permissionCheck{
		MembershipID: membership.ID,
		RoleID:       role.ID,
		Permission:   permission,
	})
}

// Permissions returns the sorted permission keys granted to the member's role.
func Permissions(ctx context.Context) ([]string, error) {
	role, err := memberRole(ctx)
	if err != nil || role == nil {
		return []string{}, err
	}

	links, err := model.Query[models.RolePermission]().WhereEq("role_id", role.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return []string{}, nil
	}

	ids := make([]int64, len(links))
	for i, link := range links {
		ids[i] = link.PermissionID
	}

	rows, err := model.Query[models.Permission]().WhereIn("id", ids).OrderBy("key").Get(ctx)
	if err != nil {
		return nil, err
	}

	keys := make([]string, len(rows))
	for i, permission := range rows {
		keys[i] = permission.Key
	}

	return keys, nil
}

// Authorize returns nil when the member holds permission, or an auth denial.
func Authorize(ctx context.Context, permission string) error {
	allowed, err := Permits(ctx, permission)
	if err != nil {
		return err
	}
	if !allowed {
		return auth.Deny("Anda tidak memiliki izin untuk tindakan ini.")
	}

	return nil
}

// Ability adapts a permission to the framework policy contract.
func Ability(permission string) auth.Ability[appmodels.User] {
	return func(ctx context.Context, _ *appmodels.User) error {
		return Authorize(ctx, permission)
	}
}

// HasRole reports whether the member holds the role with key.
func HasRole(ctx context.Context, key string) (bool, error) {
	role, err := memberRole(ctx)
	if err != nil || role == nil {
		return false, err
	}

	return role.Key == key, nil
}
