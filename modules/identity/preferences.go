package identity

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/identity/models"
)

// PreferencesInput holds the accessibility choices a user may change.
type PreferencesInput struct {
	ReducedMotion     bool
	HighContrast      bool
	FontScale         int
	ScreenReaderHints bool
}

// Preferences returns the current user's preferences, or defaults without
// storing them.
func Preferences(ctx context.Context) (*models.UserPreference, error) {
	user := appmodels.CurrentUser(ctx)
	if user == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	row, err := model.Query[models.UserPreference]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return &models.UserPreference{UserID: user.ID, FontScale: 100}, nil
		}

		return nil, err
	}

	return &row, nil
}

// UpdatePreferences upserts the current user's preferences.
func UpdatePreferences(ctx context.Context, in PreferencesInput) (*models.UserPreference, error) {
	user := appmodels.CurrentUser(ctx)
	if user == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	fontScale := in.FontScale
	if fontScale == 0 {
		fontScale = 100
	}
	if fontScale < 100 || fontScale > 200 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Skala font harus 100 sampai 200.")
	}

	existing, err := model.Query[models.UserPreference]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	values := db.Values{
		"reduced_motion":      in.ReducedMotion,
		"high_contrast":       in.HighContrast,
		"font_scale":          fontScale,
		"screen_reader_hints": in.ScreenReaderHints,
	}
	if existing.ID != 0 {
		if err := model.Update(ctx, &existing, values); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.UserPreference{
		UserID:            user.ID,
		ReducedMotion:     in.ReducedMotion,
		HighContrast:      in.HighContrast,
		FontScale:         fontScale,
		ScreenReaderHints: in.ScreenReaderHints,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}
