package automation

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/automation/models"
	"app/modules/platform"
)

// PermissionJobRunsView guards reading job execution records.
const PermissionJobRunsView = "automation.job_runs.view"

// JobRunFilter narrows a job run list.
type JobRunFilter struct {
	JobName string
	Status  models.JobRunStatus
	Limit   int
}

// StartJobRun records the start of a job in the current tenant, or a platform
// job when ctx has no school.
func StartJobRun(ctx context.Context, name string) (*models.JobRun, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama job wajib diisi maksimal 150 karakter.")
	}

	var schoolID *int64
	if school, ok := platform.SchoolFrom(ctx); ok {
		id := school.ID
		schoolID = &id
	}

	row := &models.JobRun{
		SchoolID:  schoolID,
		JobName:   name,
		Status:    models.JobRunStarted,
		StartedAt: date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// FinishJobRun records the outcome of a started job. It only finds rows of the
// current tenant, or platform rows when ctx has no school.
func FinishJobRun(ctx context.Context, id int64, runErr error) (*models.JobRun, error) {
	row, err := jobRunRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.JobRunStarted {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Job sudah selesai.")
	}

	status := models.JobRunSucceeded
	var message *string
	if runErr != nil {
		status = models.JobRunFailed
		text := runErr.Error()
		if len(text) > 2000 {
			text = text[:2000]
		}
		message = &text
	}

	finishedAt := date.Now(ctx).UTC()
	if err := model.Update(ctx, row, db.Values{
		"status":      status,
		"finished_at": finishedAt,
		"error":       message,
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// JobRuns lists runs of the current tenant, or platform runs when ctx has no
// school, newest first.
func JobRuns(ctx context.Context, filter JobRunFilter) ([]models.JobRun, error) {
	query := model.Query[models.JobRun]()
	if school, ok := platform.SchoolFrom(ctx); ok {
		query = query.WhereEq("school_id", school.ID)
	} else {
		query = query.WhereNull("school_id")
	}

	if name := strings.TrimSpace(filter.JobName); name != "" {
		query = query.WhereEq("job_name", name)
	}
	if filter.Status != "" {
		if !filter.Status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status job tidak valid.")
		}
		query = query.WhereEq("status", filter.Status)
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	return query.OrderByDesc("started_at").OrderByDesc("id").Limit(limit).Get(ctx)
}

func jobRunRow(ctx context.Context, id int64) (*models.JobRun, error) {
	row, err := model.Query[models.JobRun]().WhereEq("id", id).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Job run tidak ditemukan.")
		}

		return nil, err
	}

	if school, ok := platform.SchoolFrom(ctx); ok {
		if row.SchoolID == nil || *row.SchoolID != school.ID {
			return nil, web.Errorf(http.StatusNotFound, "Job run tidak ditemukan.")
		}
	} else if row.SchoolID != nil {
		return nil, web.Errorf(http.StatusNotFound, "Job run tidak ditemukan.")
	}

	return &row, nil
}
