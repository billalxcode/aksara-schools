package platform

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionBrandingUpdate guards changes to a school's branding.
const PermissionBrandingUpdate = "platform.branding.update"

// DefaultTheme is the preset used until a school picks another one.
const DefaultTheme = "default"

var themePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// BrandingView is the effective branding of the school in ctx: the school's
// row when it has one, with platform fallbacks otherwise.
type BrandingView struct {
	SchoolName  string  `json:"school_name"`
	DisplayName string  `json:"display_name"`
	Tagline     *string `json:"tagline"`
	Motto       *string `json:"motto"`
	Theme       string  `json:"theme"`
}

// Branding returns the effective branding of the school in ctx.
func Branding(ctx context.Context) (BrandingView, error) {
	school, err := RequireSchool(ctx)
	if err != nil {
		return BrandingView{}, err
	}

	view := BrandingView{SchoolName: school.Name, DisplayName: school.Name, Theme: DefaultTheme}

	row, err := findBranding(ctx, school.ID)
	if err != nil {
		return BrandingView{}, err
	}
	if row == nil {
		return view, nil
	}

	if row.DisplayName != nil {
		view.DisplayName = *row.DisplayName
	}
	view.Tagline = row.Tagline
	view.Motto = row.Motto
	if row.Theme != "" {
		view.Theme = row.Theme
	}

	return view, nil
}

// BrandingInput holds the editable branding fields. Assets are not accepted
// until the documents module stores files.
type BrandingInput struct {
	DisplayName string
	Tagline     string
	Motto       string
	Theme       string
}

// UpdateBranding stores the branding of the school in ctx.
func UpdateBranding(ctx context.Context, in BrandingInput) (*models.SchoolBranding, error) {
	school, err := RequireSchool(ctx)
	if err != nil {
		return nil, err
	}

	displayName := strings.TrimSpace(in.DisplayName)
	if len(displayName) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama tampilan maksimal 100 karakter.")
	}

	tagline := strings.TrimSpace(in.Tagline)
	if len(tagline) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tagline maksimal 150 karakter.")
	}

	motto := strings.TrimSpace(in.Motto)
	if len(motto) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Motto maksimal 150 karakter.")
	}

	theme := strings.TrimSpace(in.Theme)
	if theme == "" {
		theme = DefaultTheme
	}
	if len(theme) > 40 || !themePattern.MatchString(theme) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tema tidak valid.")
	}

	row, err := findBranding(ctx, school.ID)
	if err != nil {
		return nil, err
	}
	if row != nil {
		if err := model.Update(ctx, row, db.Values{
			"display_name": nullableString(displayName),
			"tagline":      nullableString(tagline),
			"motto":        nullableString(motto),
			"theme":        theme,
		}); err != nil {
			return nil, err
		}

		return row, nil
	}

	row = &models.SchoolBranding{
		SchoolID:    school.ID,
		DisplayName: nullableString(displayName),
		Tagline:     nullableString(tagline),
		Motto:       nullableString(motto),
		Theme:       theme,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Branding sekolah sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

func findBranding(ctx context.Context, schoolID int64) (*models.SchoolBranding, error) {
	row, err := model.Query[models.SchoolBranding]().WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}
