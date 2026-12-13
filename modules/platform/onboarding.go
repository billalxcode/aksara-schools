package platform

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/platform/models"
)

// OnboardingStep is one checklist entry in the code catalog.
type OnboardingStep struct {
	Key         string
	Title       string
	Description string
}

// onboardingCatalog is provisional: the final checklist per role is not
// decided yet.
var onboardingCatalog = []OnboardingStep{
	{Key: "school_profile", Title: "Lengkapi profil sekolah", Description: "Nama, kontak, dan alamat sekolah."},
	{Key: "branding", Title: "Atur branding", Description: "Nama tampilan dan tema sekolah."},
	{Key: "domains", Title: "Siapkan domain", Description: "Subdomain atau domain custom."},
	{Key: "admin_users", Title: "Tambahkan admin", Description: "Kelola akun dan role sekolah."},
	{Key: "roles_review", Title: "Tinjau role", Description: "Sesuaikan role dan permission."},
	{Key: "calendar_setup", Title: "Isi kalender", Description: "Event dan hari penting sekolah."},
	{Key: "feature_selection", Title: "Pilih fitur", Description: "Aktifkan modul yang dipakai."},
	{Key: "data_import", Title: "Impor data awal", Description: "Siswa, guru, dan data lain."},
}

// OnboardingItem is one catalog step with the school's effective status.
type OnboardingItem struct {
	Key         string                  `json:"key"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Status      models.OnboardingStatus `json:"status"`
	CompletedAt *time.Time              `json:"completed_at"`
}

// OnboardingSummary is the checklist of one school.
type OnboardingSummary struct {
	Completed int              `json:"completed"`
	Total     int              `json:"total"`
	Items     []OnboardingItem `json:"items"`
}

// Onboarding returns the checklist with the school's progress.
func Onboarding(ctx context.Context) (OnboardingSummary, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return OnboardingSummary{}, err
	}

	rows, err := model.Query[models.SchoolOnboardingStep]().WhereEq("school_id", schoolID).Get(ctx)
	if err != nil {
		return OnboardingSummary{}, err
	}
	byKey := make(map[string]models.SchoolOnboardingStep, len(rows))
	for _, row := range rows {
		byKey[row.StepKey] = row
	}

	summary := OnboardingSummary{Total: len(onboardingCatalog), Items: make([]OnboardingItem, 0, len(onboardingCatalog))}
	for _, step := range onboardingCatalog {
		item := OnboardingItem{
			Key:         step.Key,
			Title:       step.Title,
			Description: step.Description,
			Status:      models.OnboardingStatusPending,
		}
		if row, ok := byKey[step.Key]; ok {
			item.Status = row.Status
			item.CompletedAt = row.CompletedAt
		}
		if item.Status == models.OnboardingStatusCompleted {
			summary.Completed++
		}
		summary.Items = append(summary.Items, item)
	}

	return summary, nil
}

// CompleteOnboardingStep marks a step completed for the current user.
func CompleteOnboardingStep(ctx context.Context, key string) (*models.SchoolOnboardingStep, error) {
	return setOnboardingStatus(ctx, key, models.OnboardingStatusCompleted)
}

// SkipOnboardingStep marks a step skipped. It never downgrades a completed
// step.
func SkipOnboardingStep(ctx context.Context, key string) (*models.SchoolOnboardingStep, error) {
	return setOnboardingStatus(ctx, key, models.OnboardingStatusSkipped)
}

func setOnboardingStatus(ctx context.Context, key string, status models.OnboardingStatus) (*models.SchoolOnboardingStep, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	user := appmodels.CurrentUser(ctx)
	if user == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}
	if !knownOnboardingStep(key) {
		return nil, web.Errorf(http.StatusNotFound, "Langkah onboarding tidak ditemukan.")
	}

	row, err := model.Query[models.SchoolOnboardingStep]().
		WhereEq("school_id", schoolID).
		WhereEq("step_key", key).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	if err == nil {
		if row.Status == models.OnboardingStatusCompleted {
			return &row, nil
		}

		values := db.Values{"status": status, "completed_by": user.ID}
		if status == models.OnboardingStatusCompleted {
			values["completed_at"] = date.Now(ctx).UTC()
		}
		if err := model.Update(ctx, &row, values); err != nil {
			return nil, err
		}

		return &row, nil
	}

	row = models.SchoolOnboardingStep{
		SchoolID:    schoolID,
		StepKey:     key,
		Status:      status,
		CompletedBy: &user.ID,
	}
	if status == models.OnboardingStatusCompleted {
		now := date.Now(ctx).UTC()
		row.CompletedAt = &now
	}
	if err := model.Create(ctx, &row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Langkah onboarding sudah tercatat.")
		}

		return nil, err
	}

	return &row, nil
}

func knownOnboardingStep(key string) bool {
	for _, step := range onboardingCatalog {
		if step.Key == key {
			return true
		}
	}

	return false
}
