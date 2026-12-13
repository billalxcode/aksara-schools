package platform

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionBackupsManage guards starting and reading a school's backups.
const PermissionBackupsManage = "platform.backups.manage"

// BackupDriver performs the actual backup. The real driver is not built yet.
type BackupDriver interface {
	Backup(ctx context.Context, run *models.BackupRun) (path string, size int64, err error)
}

// BackupInput describes a backup to start. SchoolID falls back to the tenant
// in ctx; a full platform backup has no school.
type BackupInput struct {
	SchoolID *int64
	Type     models.BackupType
}

// StartBackup records a run and hands it to driver. A driver failure is kept
// as a failed run and returned to the caller.
func StartBackup(ctx context.Context, in BackupInput, driver BackupDriver) (*models.BackupRun, error) {
	if driver == nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Driver backup tidak tersedia.")
	}

	schoolID := in.SchoolID
	if schoolID == nil {
		if school, ok := SchoolFrom(ctx); ok {
			id := school.ID
			schoolID = &id
		}
	}
	if schoolID != nil {
		if _, err := model.Query[models.School]().WhereEq("id", *schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Sekolah tidak ditemukan.")
			}

			return nil, err
		}
	}

	backupType := in.Type
	if backupType == "" {
		backupType = models.BackupTypeTenant
		if schoolID == nil {
			backupType = models.BackupTypeFull
		}
	}
	if !backupType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe backup tidak valid.")
	}
	if backupType == models.BackupTypeFull && schoolID != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Backup penuh tidak memiliki sekolah.")
	}
	if backupType == models.BackupTypeTenant && schoolID == nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Backup tenant membutuhkan sekolah.")
	}

	started := date.Now(ctx).UTC()
	run := &models.BackupRun{
		SchoolID:  schoolID,
		Type:      backupType,
		Status:    models.BackupStatusProcessing,
		StartedAt: &started,
	}
	if err := model.Create(ctx, run); err != nil {
		return nil, err
	}

	path, size, backupErr := driver.Backup(ctx, run)
	finished := date.Now(ctx).UTC()

	values := db.Values{
		"status":       models.BackupStatusCompleted,
		"finished_at":  finished,
		"storage_path": path,
		"size_bytes":   size,
	}
	if backupErr != nil {
		values = db.Values{"status": models.BackupStatusFailed, "finished_at": finished}
	}
	if err := model.Update(ctx, run, values); err != nil {
		return nil, err
	}
	if backupErr != nil {
		return run, backupErr
	}

	return run, nil
}

// BackupRuns lists the backups visible from ctx: one school's runs, or the
// platform's full runs when there is no tenant.
func BackupRuns(ctx context.Context) ([]models.BackupRun, error) {
	query := model.Query[models.BackupRun]()
	if school, ok := SchoolFrom(ctx); ok {
		query = query.WhereEq("school_id", school.ID)
	} else {
		query = query.WhereNull("school_id")
	}

	return query.OrderByDesc("id").Limit(50).Get(ctx)
}
