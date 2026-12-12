package platform

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/platform/models"
)

// platformAdminKey keeps the platform administrator out of reach of other
// packages.
type platformAdminKey struct{}

// WithPlatformAdmin returns a copy of ctx carrying admin.
func WithPlatformAdmin(ctx context.Context, admin *models.PlatformAdmin) context.Context {
	return context.WithValue(ctx, platformAdminKey{}, admin)
}

// PlatformAdminFrom returns the platform administrator attached to ctx.
func PlatformAdminFrom(ctx context.Context) (*models.PlatformAdmin, bool) {
	admin, ok := ctx.Value(platformAdminKey{}).(*models.PlatformAdmin)

	return admin, ok && admin != nil
}

// IsPlatformAdmin reports whether ctx carries a platform administrator.
func IsPlatformAdmin(ctx context.Context) bool {
	_, ok := PlatformAdminFrom(ctx)

	return ok
}

// HasPlatformRole reports whether the administrator in ctx holds role.
func HasPlatformRole(ctx context.Context, role models.PlatformRole) bool {
	admin, ok := PlatformAdminFrom(ctx)

	return ok && admin.Role == role
}

// RequirePlatformAdmin rejects requests from anyone without an active
// platform administrator row. An optional Roles list narrows the gate. It
// never loads tenant data.
type RequirePlatformAdmin struct {
	Roles []models.PlatformRole
}

func (m RequirePlatformAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authenticated(r); err != nil {
		return AbortRequest(r, http.StatusUnauthorized, "unauthenticated", "Silakan masuk terlebih dahulu.")
	}

	user := appmodels.CurrentUser(r)
	admin, err := model.Query[models.PlatformAdmin]().
		WhereEq("user_id", user.ID).
		WhereEq("is_active", true).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return AbortRequest(r, http.StatusForbidden, "forbidden", "Anda bukan admin platform.")
		}

		return web.Fail(err)
	}

	if len(m.Roles) > 0 && !slices.Contains(m.Roles, admin.Role) {
		return AbortRequest(r, http.StatusForbidden, "forbidden", "Anda tidak memiliki akses untuk tindakan ini.")
	}

	return next(r.WithContext(WithPlatformAdmin(r.Context(), &admin)))
}
