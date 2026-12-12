package platform

import (
	"context"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// ErrNoTenant reports work that needs a tenant but has no school context.
var ErrNoTenant = web.Errorf(http.StatusNotFound, "Konteks sekolah tidak ditemukan.")

// ErrTenantUnavailable reports a school that is missing or no longer active.
var ErrTenantUnavailable = web.Errorf(http.StatusForbidden, "Sekolah tidak aktif atau tidak ditemukan.")

// SchoolQuery returns a query for T already restricted to the school in ctx.
// Tenant tables must be read through this helper instead of model.Query.
func SchoolQuery[T any](ctx context.Context) (*model.Builder[T], error) {
	school, ok := SchoolFrom(ctx)
	if !ok {
		return nil, ErrNoTenant
	}

	return model.Query[T]().WhereEq("school_id", school.ID), nil
}

// SchoolFromRoute resolves the model T from the route parameter param inside
// the current tenant. A row belonging to another school is a 404.
func SchoolFromRoute[T any](r *web.Request, param string) (T, error) {
	var zero T

	builder, err := SchoolQuery[T](r)
	if err != nil {
		return zero, err
	}

	return builder.FromRoute(r, param)
}

// SchoolFromRouteBy resolves the model T from the route parameter param
// matched against column inside the current tenant.
func SchoolFromRouteBy[T any](r *web.Request, param, column string) (T, error) {
	var zero T

	builder, err := SchoolQuery[T](r)
	if err != nil {
		return zero, err
	}

	return builder.FromRouteBy(r, param, column)
}

// Summary is the public tenant shape shared with Inertia pages.
type Summary struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
	Slug      string `json:"slug"`
	Type      string `json:"type"`
	Timezone  string `json:"timezone"`
	Locale    string `json:"locale"`
}

// Summarize builds the safe tenant shape from a school row.
func Summarize(school *models.School) Summary {
	shortName := school.Name
	if school.ShortName != nil {
		shortName = *school.ShortName
	}

	return Summary{
		ID:        school.ID,
		Name:      school.Name,
		ShortName: shortName,
		Slug:      school.Slug,
		Type:      string(school.SchoolType),
		Timezone:  school.Timezone,
		Locale:    school.Locale,
	}
}
