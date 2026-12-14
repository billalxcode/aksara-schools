package automation

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/automation/models"
	documentsmodels "app/modules/documents/models"
	"app/modules/platform"
)

const (
	// PermissionDataMigrationView guards reading the migration ledger.
	PermissionDataMigrationView = "automation.data_migration.view"
	// PermissionDataMigrationManage guards starting and finishing migrations.
	PermissionDataMigrationManage = "automation.data_migration.manage"
)

var migrationCountKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// DataMigrationInput describes a migration to start.
type DataMigrationInput struct {
	SourceSystem string
	SourceFileID *int64
	Mapping      map[string]string
	CreatedBy    *int64
}

// StartDataMigration opens a running migration for the school in ctx.
func StartDataMigration(ctx context.Context, in DataMigrationInput) (*models.DataMigrationRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	source := strings.TrimSpace(in.SourceSystem)
	if source == "" || len(source) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sumber sistem wajib diisi maksimal 100 karakter.")
	}

	if in.SourceFileID != nil {
		if _, err := model.Query[documentsmodels.File]().WhereEq("id", *in.SourceFileID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "File sumber tidak ditemukan.")
			}

			return nil, err
		}
	}

	mapping, err := normalizeMapping(in.Mapping)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx).UTC()
	row := &models.DataMigrationRun{
		SchoolID:     schoolID,
		SourceSystem: source,
		SourceFileID: in.SourceFileID,
		Mapping:      mapping,
		Status:       models.DataMigrationRunning,
		StartedAt:    &now,
		CreatedBy:    in.CreatedBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CompleteDataMigration closes a running migration with its counts.
func CompleteDataMigration(ctx context.Context, id int64, counts map[string]int) (*models.DataMigrationRun, error) {
	row, err := migrationRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.DataMigrationRunning {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Migrasi tidak sedang berjalan.")
	}

	normalized, err := normalizeCounts(counts)
	if err != nil {
		return nil, err
	}

	finished := date.Now(ctx).UTC()
	if err := model.Update(ctx, row, db.Values{
		"status":      models.DataMigrationCompleted,
		"counts":      normalized,
		"finished_at": finished,
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// FailDataMigration closes a running migration with an error message.
func FailDataMigration(ctx context.Context, id int64, message string) (*models.DataMigrationRun, error) {
	row, err := migrationRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.DataMigrationRunning {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Migrasi tidak sedang berjalan.")
	}

	message = strings.TrimSpace(message)
	if message == "" || len(message) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pesan error wajib diisi maksimal 2000 karakter.")
	}

	finished := date.Now(ctx).UTC()
	if err := model.Update(ctx, row, db.Values{
		"status":      models.DataMigrationFailed,
		"error":       message,
		"finished_at": finished,
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// DataMigrationRuns lists the school's runs, newest first.
func DataMigrationRuns(ctx context.Context) ([]models.DataMigrationRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.DataMigrationRun]().WhereEq("school_id", schoolID).OrderByDesc("id").Get(ctx)
}

func migrationRow(ctx context.Context, id int64) (*models.DataMigrationRun, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.DataMigrationRun]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Migrasi tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func normalizeMapping(input map[string]string) (*db.JSON[map[string]string], error) {
	if input == nil {
		return nil, nil
	}
	if len(input) > 200 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Mapping maksimal 200 kolom.")
	}

	normalized := make(map[string]string, len(input))
	for key, value := range input {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || len(key) > 100 || len(value) > 100 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Mapping tidak valid.")
		}
		normalized[key] = value
	}

	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	if len(encoded) > 16<<10 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Mapping terlalu besar.")
	}

	column := db.NewJSON(normalized)

	return &column, nil
}

func normalizeCounts(input map[string]int) (*db.JSON[map[string]int], error) {
	if len(input) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Hitungan maksimal 50 baris.")
	}

	normalized := make(map[string]int, len(input))
	for key, value := range input {
		key = strings.TrimSpace(key)
		if len(key) > 60 || !migrationCountKeyPattern.MatchString(key) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci hitungan tidak valid.")
		}
		if value < 0 || value > 1_000_000_000 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai hitungan tidak valid.")
		}
		normalized[key] = value
	}

	column := db.NewJSON(normalized)

	return &column, nil
}
