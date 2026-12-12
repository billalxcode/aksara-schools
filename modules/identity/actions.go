package identity

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/identity/models"
	"app/modules/platform"
)

// RoleInput describes a custom role and the permissions it grants.
type RoleInput struct {
	Name        string
	Permissions []string
}

// CreateRole creates a custom role for the school in ctx and syncs its
// permissions in one transaction.
func CreateRole(ctx context.Context, in RoleInput) (*models.Role, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama role wajib diisi.")
	}
	key := roleKey(name)
	if key == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama role tidak valid.")
	}

	var role *models.Role
	err = db.Transaction(ctx, func(ctx context.Context) error {
		role = &models.Role{
			SchoolID: &schoolID,
			Key:      key,
			Name:     name,
			Type:     models.RoleTypeCustom,
		}
		if err := model.Create(ctx, role); err != nil {
			if db.IsUniqueViolation(err) {
				return web.Errorf(http.StatusUnprocessableEntity, "Nama role sudah dipakai.")
			}

			return err
		}

		return SyncRolePermissions(ctx, role, in.Permissions)
	})
	if err != nil {
		return nil, err
	}

	return role, nil
}

// UpdateRole renames a custom role and replaces its permissions when
// in.Permissions is not nil. The role key never changes.
func UpdateRole(ctx context.Context, role *models.Role, in RoleInput) error {
	if err := authorizeCustomRole(ctx, role); err != nil {
		return err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return web.Errorf(http.StatusUnprocessableEntity, "Nama role wajib diisi.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, role, db.Values{"name": name}); err != nil {
			return err
		}
		if in.Permissions == nil {
			return nil
		}

		return SyncRolePermissions(ctx, role, in.Permissions)
	})
}

// DeleteRole removes an unused custom role and its permission links.
func DeleteRole(ctx context.Context, role *models.Role) error {
	if err := authorizeCustomRole(ctx, role); err != nil {
		return err
	}

	used, err := model.Query[models.SchoolMembership]().WhereEq("role_id", role.ID).Exists(ctx)
	if err != nil {
		return err
	}
	if used {
		return web.Errorf(http.StatusUnprocessableEntity, "Role masih dipakai anggota sekolah.")
	}

	return model.Delete(ctx, role)
}

// SyncRolePermissions replaces the role's permissions with keys. Every key
// must exist in the permission catalog.
func SyncRolePermissions(ctx context.Context, role *models.Role, keys []string) error {
	if err := authorizeCustomRole(ctx, role); err != nil {
		return err
	}

	seen := make(map[string]bool, len(keys))
	ids := make([]int64, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true

		permission, err := model.Query[models.Permission]().WhereEq("key", key).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return web.Errorf(http.StatusUnprocessableEntity, "Permission %s tidak dikenal.", key)
			}

			return err
		}
		ids = append(ids, permission.ID)
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.RolePermission]().WhereEq("role_id", role.ID).Delete(ctx); err != nil {
			return err
		}

		for _, id := range ids {
			link := &models.RolePermission{RoleID: role.ID, PermissionID: id}
			if err := model.Create(ctx, link); err != nil {
				return err
			}
		}

		return nil
	})
}

// AssignRole gives a membership a built-in role or a custom role from the same
// school. The context school must match the membership.
func AssignRole(ctx context.Context, membership *models.SchoolMembership, roleID int64) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}
	if membership == nil || membership.SchoolID != schoolID {
		return web.Errorf(http.StatusNotFound, "Anggota sekolah tidak ditemukan.")
	}

	role, err := model.Query[models.Role]().WhereEq("id", roleID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Role tidak ditemukan.")
		}

		return err
	}
	if role.SchoolID != nil && *role.SchoolID != schoolID {
		return web.Errorf(http.StatusNotFound, "Role tidak ditemukan.")
	}

	return model.Update(ctx, membership, db.Values{"role_id": role.ID})
}

func authorizeCustomRole(ctx context.Context, role *models.Role) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}
	if role == nil || (role.SchoolID != nil && *role.SchoolID != schoolID) {
		return web.Errorf(http.StatusNotFound, "Role tidak ditemukan.")
	}
	if role.SchoolID == nil || role.Type != models.RoleTypeCustom || role.IsLocked {
		return web.Errorf(http.StatusForbidden, "Role bawaan tidak dapat diubah.")
	}

	return nil
}

// roleKey turns a role name into a stable lowercase key.
func roleKey(name string) string {
	var b strings.Builder
	dash := false
	for _, char := range strings.ToLower(name) {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			b.WriteRune(char)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}

	return strings.Trim(b.String(), "-")
}
