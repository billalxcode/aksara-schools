package platform

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/log"
	"go.laravel.com/model"

	"app/modules/platform/models"
)

// schoolKey keeps the tenant out of reach of other packages: only this
// package can read or write the school attached to a context.
type schoolKey struct{}

// WithSchool returns a copy of ctx carrying school. Callers must not mutate
// the school after attaching it; load a fresh copy and build a new context
// instead.
func WithSchool(ctx context.Context, school *models.School) context.Context {
	ctx = context.WithValue(ctx, schoolKey{}, school)

	return log.With(ctx, "school_id", school.ID)
}

// SchoolFrom returns the school attached to ctx, if any. It never infers a
// tenant from request input.
func SchoolFrom(ctx context.Context) (*models.School, bool) {
	school, ok := ctx.Value(schoolKey{}).(*models.School)

	return school, ok && school != nil
}

// SchoolID returns the ID of the school attached to ctx.
func SchoolID(ctx context.Context) (int64, error) {
	school, ok := SchoolFrom(ctx)
	if !ok {
		return 0, ErrNoTenant
	}

	return school.ID, nil
}

// RequireSchool returns the school attached to ctx or ErrNoTenant.
func RequireSchool(ctx context.Context) (*models.School, error) {
	school, ok := SchoolFrom(ctx)
	if !ok {
		return nil, ErrNoTenant
	}

	return school, nil
}

// WithSchoolID loads the active school with id and returns a context carrying
// it. Background work uses this to restore the tenant from its payload rather
// than from a request.
func WithSchoolID(ctx context.Context, id int64) (context.Context, error) {
	school, err := model.Query[models.School]().
		WhereEq("id", id).
		WhereEq("status", models.SchoolStatusActive).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return ctx, ErrTenantUnavailable
		}

		return ctx, err
	}

	return WithSchool(ctx, &school), nil
}
