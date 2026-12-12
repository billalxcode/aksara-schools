package platform

import (
	"context"
	"hash/fnv"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

var featureKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)

// ModuleEnabled reports whether the school in ctx has enabled module key.
// Modules are off until a school activates them.
func ModuleEnabled(ctx context.Context, key string) (bool, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return false, err
	}

	row, err := findModule(ctx, schoolID, key)
	if err != nil || row == nil {
		return false, err
	}

	return row.Status == models.ModuleStatusEnabled, nil
}

// FeatureEnabled reports whether feature key is on for the school in ctx. A
// platform default is required, a platform kill switch wins, a school may
// narrow but never widen, and rollout is deterministic per school.
func FeatureEnabled(ctx context.Context, key string) (bool, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return false, err
	}

	platformFlag, err := findFlag(ctx, nil, key)
	if err != nil {
		return false, err
	}
	if platformFlag == nil || !platformFlag.Enabled {
		return false, nil
	}

	schoolFlag, err := findFlag(ctx, &schoolID, key)
	if err != nil {
		return false, err
	}
	if schoolFlag != nil && !schoolFlag.Enabled {
		return false, nil
	}

	rollout := platformFlag.RolloutPercent
	if schoolFlag != nil && schoolFlag.RolloutPercent < rollout {
		rollout = schoolFlag.RolloutPercent
	}

	return rolloutBucket(key, schoolID) < rollout, nil
}

// EnableModule activates an installed module for one school.
func EnableModule(ctx context.Context, schoolID int64, key, reason string) (*models.SchoolModule, error) {
	return setModuleStatus(ctx, schoolID, key, models.ModuleStatusEnabled, reason)
}

// DisableModule deactivates a module for one school without deleting data.
func DisableModule(ctx context.Context, schoolID int64, key, reason string) (*models.SchoolModule, error) {
	return setModuleStatus(ctx, schoolID, key, models.ModuleStatusDisabled, reason)
}

func setModuleStatus(ctx context.Context, schoolID int64, key string, status models.ModuleStatus, reason string) (*models.SchoolModule, error) {
	key = strings.TrimSpace(key)
	if len(key) > 40 || !featureKeyPattern.MatchString(key) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci modul tidak valid.")
	}

	if _, err := model.Query[models.School]().WhereEq("id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sekolah tidak ditemukan.")
		}

		return nil, err
	}

	reason = strings.TrimSpace(reason)
	if len(reason) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alasan maksimal 255 karakter.")
	}
	var note *string
	if reason != "" {
		note = &reason
	}

	row, err := findModule(ctx, schoolID, key)
	if err != nil {
		return nil, err
	}
	if row != nil {
		if err := model.Update(ctx, row, db.Values{"status": status, "reason": note}); err != nil {
			return nil, err
		}

		return row, nil
	}

	row = &models.SchoolModule{SchoolID: schoolID, ModuleKey: key, Status: status, Reason: note}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Modul sudah terdaftar untuk sekolah ini.")
		}

		return nil, err
	}

	return row, nil
}

// SetFeatureFlag upserts a platform default (schoolID nil) or a school
// override.
func SetFeatureFlag(ctx context.Context, schoolID *int64, key string, enabled bool, rollout int) (*models.FeatureFlag, error) {
	key = strings.TrimSpace(key)
	if len(key) > 80 || !featureKeyPattern.MatchString(key) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci fitur tidak valid.")
	}
	if rollout < 0 || rollout > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rollout harus 0 sampai 100.")
	}

	if schoolID != nil {
		if _, err := model.Query[models.School]().WhereEq("id", *schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Sekolah tidak ditemukan.")
			}

			return nil, err
		}
	}

	row, err := findFlag(ctx, schoolID, key)
	if err != nil {
		return nil, err
	}
	if row != nil {
		if err := model.Update(ctx, row, db.Values{"enabled": enabled, "rollout_percent": rollout}); err != nil {
			return nil, err
		}

		return row, nil
	}

	row = &models.FeatureFlag{SchoolID: schoolID, Key: key, Enabled: enabled, RolloutPercent: rollout}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Fitur sudah terdaftar pada scope ini.")
		}

		return nil, err
	}

	return row, nil
}

// RequireModule rejects requests for a module the school has not enabled.
type RequireModule struct {
	Key string
}

func (m RequireModule) Handle(r *web.Request, next web.Next) *web.Response {
	enabled, err := ModuleEnabled(r, m.Key)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return AbortRequest(r, http.StatusForbidden, "module_disabled", "Modul ini tidak aktif untuk sekolah Anda.")
	}

	return next(r)
}

// RequireFeature rejects requests for a feature the school may not use.
type RequireFeature struct {
	Key string
}

func (m RequireFeature) Handle(r *web.Request, next web.Next) *web.Response {
	enabled, err := FeatureEnabled(r, m.Key)
	if err != nil {
		return web.Fail(err)
	}
	if !enabled {
		return AbortRequest(r, http.StatusForbidden, "feature_disabled", "Fitur ini tidak tersedia untuk sekolah Anda.")
	}

	return next(r)
}

func findModule(ctx context.Context, schoolID int64, key string) (*models.SchoolModule, error) {
	row, err := model.Query[models.SchoolModule]().
		WhereEq("school_id", schoolID).
		WhereEq("module_key", key).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}

func findFlag(ctx context.Context, schoolID *int64, key string) (*models.FeatureFlag, error) {
	query := model.Query[models.FeatureFlag]().WhereEq("key", key)
	if schoolID == nil {
		query = query.WhereNull("school_id")
	} else {
		query = query.WhereEq("school_id", *schoolID)
	}

	row, err := query.First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}

// rolloutBucket maps a school and key to a stable bucket from 0 to 99.
func rolloutBucket(key string, schoolID int64) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(key + ":" + strconv.FormatInt(schoolID, 10)))

	return int(hash.Sum32() % 100)
}
