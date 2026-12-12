package platform

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionLocalizationUpdate guards changes to a school's locale and
// timezone.
const PermissionLocalizationUpdate = "platform.localization.update"

const (
	// DefaultLocale is used when a school has none.
	DefaultLocale = "id"
	// DefaultTimezone anchors school times when none is set.
	DefaultTimezone = "Asia/Jakarta"
	// DateFormat is the deterministic display format for dates.
	DateFormat = "2006-01-02"
	// DateTimeFormat is the deterministic display format for timestamps.
	DateTimeFormat = "2006-01-02 15:04:05"
)

var localePattern = regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?$`)

// Locale returns the school's locale, or the platform default.
func Locale(ctx context.Context) string {
	school, ok := SchoolFrom(ctx)
	if !ok || school.Locale == "" {
		return DefaultLocale
	}

	return school.Locale
}

// Location returns the school's timezone. An invalid stored timezone is an
// error rather than a silent fallback, because it would shift dates.
func Location(ctx context.Context) (*time.Location, error) {
	timezone := DefaultTimezone
	if school, ok := SchoolFrom(ctx); ok && school.Timezone != "" {
		timezone = school.Timezone
	}

	location, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, web.Errorf(http.StatusInternalServerError, "Timezone sekolah tidak valid.")
	}

	return location, nil
}

// InTimezone converts t to the school's timezone.
func InTimezone(ctx context.Context, t time.Time) (time.Time, error) {
	location, err := Location(ctx)
	if err != nil {
		return time.Time{}, err
	}

	return t.In(location), nil
}

// FormatDate renders t as a date in the school's timezone.
func FormatDate(ctx context.Context, t time.Time) (string, error) {
	local, err := InTimezone(ctx, t)
	if err != nil {
		return "", err
	}

	return local.Format(DateFormat), nil
}

// FormatDateTime renders t as a timestamp in the school's timezone.
func FormatDateTime(ctx context.Context, t time.Time) (string, error) {
	local, err := InTimezone(ctx, t)
	if err != nil {
		return "", err
	}

	return local.Format(DateTimeFormat), nil
}

// ValidLocale reports whether locale follows the supported shape.
func ValidLocale(locale string) bool {
	return localePattern.MatchString(locale)
}

// ValidTimezone reports whether the timezone database knows timezone.
func ValidTimezone(timezone string) bool {
	_, err := time.LoadLocation(timezone)

	return err == nil
}

// LocalizationInput holds the editable locale and timezone.
type LocalizationInput struct {
	Locale   string
	Timezone string
}

// UpdateSchoolLocalization stores the locale and timezone of the school in
// ctx. It changes no other column.
func UpdateSchoolLocalization(ctx context.Context, in LocalizationInput) (*models.School, error) {
	current, err := RequireSchool(ctx)
	if err != nil {
		return nil, err
	}

	locale := strings.TrimSpace(in.Locale)
	if locale == "" {
		locale = DefaultLocale
	}
	if !ValidLocale(locale) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Locale tidak valid.")
	}

	timezone := strings.TrimSpace(in.Timezone)
	if timezone == "" {
		timezone = DefaultTimezone
	}
	if !ValidTimezone(timezone) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Timezone tidak valid.")
	}

	school, err := model.Query[models.School]().WhereEq("id", current.ID).First(ctx)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &school, db.Values{"locale": locale, "timezone": timezone}); err != nil {
		return nil, err
	}

	return &school, nil
}
