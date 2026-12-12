package platform

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionSettingsUpdate guards changes to a school's settings.
const PermissionSettingsUpdate = "platform.settings.update"

var settingKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Setting reads the school's override for group and key, or fallback when the
// school has none. The school comes from ctx.
func Setting[T any](ctx context.Context, group, key string, fallback T) (T, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return fallback, err
	}

	row, err := findSetting(ctx, schoolID, group, key)
	if err != nil || row == nil {
		return fallback, err
	}

	value, err := decodeSetting[T](row)
	if err != nil {
		return fallback, err
	}

	return value, nil
}

// SetSetting stores the school's override for group and key. A setting locked
// by the platform is refused.
func SetSetting[T any](ctx context.Context, group, key string, value T) error {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return err
	}
	if err := validateSettingKey(group, key); err != nil {
		return err
	}

	row, err := findSetting(ctx, schoolID, group, key)
	if err != nil {
		return err
	}
	if row != nil {
		if row.IsLocked {
			return web.Errorf(http.StatusForbidden, "Pengaturan ini dikunci oleh platform.")
		}

		return model.Update(ctx, row, db.Values{"value": db.NewJSON[any](value)})
	}

	row = &models.SchoolSetting{
		SchoolID: schoolID,
		Group:    group,
		Key:      key,
		Value:    db.NewJSON[any](value),
	}

	return model.Create(ctx, row)
}

// DeleteSetting removes the school's override so reads use the fallback again.
// A setting locked by the platform is refused; a missing row is a no-op.
func DeleteSetting(ctx context.Context, group, key string) error {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return err
	}
	if err := validateSettingKey(group, key); err != nil {
		return err
	}

	row, err := findSetting(ctx, schoolID, group, key)
	if err != nil || row == nil {
		return err
	}
	if row.IsLocked {
		return web.Errorf(http.StatusForbidden, "Pengaturan ini dikunci oleh platform.")
	}

	return model.Delete(ctx, row)
}

func findSetting(ctx context.Context, schoolID int64, group, key string) (*models.SchoolSetting, error) {
	row, err := model.Query[models.SchoolSetting]().
		WhereEq("school_id", schoolID).
		WhereEq("group", group).
		WhereEq("key", key).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}

func decodeSetting[T any](row *models.SchoolSetting) (T, error) {
	var value T

	data, err := json.Marshal(row.Value.V)
	if err != nil {
		return value, err
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return value, err
	}

	return value, nil
}

func validateSettingKey(group, key string) error {
	if len(group) > 60 || len(key) > 80 || !settingKeyPattern.MatchString(group) || !settingKeyPattern.MatchString(key) {
		return web.Errorf(http.StatusUnprocessableEntity, "Kunci pengaturan tidak valid.")
	}

	return nil
}
