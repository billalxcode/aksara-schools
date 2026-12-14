package platform

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

var releaseVersionPattern = regexp.MustCompile(`^[A-Za-z0-9._+-]+$`)

// ReleaseInput describes a release note.
type ReleaseInput struct {
	Version   string
	Title     string
	Notes     string
	CreatedBy *int64
}

// CreateRelease stores a draft release note.
func CreateRelease(ctx context.Context, in ReleaseInput) (*models.Release, error) {
	version := strings.TrimSpace(in.Version)
	if version == "" || len(version) > 50 || !releaseVersionPattern.MatchString(version) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Versi tidak valid.")
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	notes := strings.TrimSpace(in.Notes)
	if len(notes) > 20000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 20000 karakter.")
	}
	var notesPtr *string
	if notes != "" {
		notesPtr = &notes
	}

	row := &models.Release{
		Version:   version,
		Title:     title,
		Notes:     notesPtr,
		Status:    models.ReleaseDraft,
		CreatedBy: in.CreatedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Versi sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// PublishRelease makes a draft note visible to tenants.
func PublishRelease(ctx context.Context, id int64) (*models.Release, error) {
	row, err := releaseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status == models.ReleasePublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rilis sudah diterbitkan.")
	}

	now := date.Now(ctx).UTC()
	if err := model.Update(ctx, row, db.Values{"status": models.ReleasePublished, "released_at": now}); err != nil {
		return nil, err
	}

	return row, nil
}

// Releases lists published release notes, newest first.
func Releases(ctx context.Context) ([]models.Release, error) {
	return model.Query[models.Release]().
		WhereEq("status", models.ReleasePublished).
		OrderByDesc("released_at").
		OrderByDesc("id").
		Get(ctx)
}

// Release returns one published release note.
func Release(ctx context.Context, id int64) (*models.Release, error) {
	row, err := releaseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.ReleasePublished {
		return nil, web.Errorf(http.StatusNotFound, "Rilis tidak ditemukan.")
	}

	return row, nil
}

func releaseRow(ctx context.Context, id int64) (*models.Release, error) {
	row, err := model.Query[models.Release]().WhereEq("id", id).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rilis tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
