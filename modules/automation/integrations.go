package automation

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/automation/models"
	"app/modules/platform"
)

// PermissionIntegrationsManage guards reading and changing integrations.
const PermissionIntegrationsManage = "automation.integrations.manage"

var integrationKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// IntegrationConfig is one provider's credential map.
type IntegrationConfig map[string]string

// SaveIntegration encrypts and upserts a provider configuration for the
// school in ctx. A new integration starts disabled.
func SaveIntegration(ctx context.Context, provider, category string, config IntegrationConfig) (*models.SchoolIntegration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	provider = strings.TrimSpace(provider)
	if len(provider) > 60 || !integrationKeyPattern.MatchString(provider) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Provider tidak valid.")
	}

	category = strings.TrimSpace(category)
	if len(category) > 40 || !integrationKeyPattern.MatchString(category) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kategori tidak valid.")
	}

	if len(config) == 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Konfigurasi integrasi wajib diisi.")
	}
	total := 0
	for key, value := range config {
		if len(key) > 60 || !integrationKeyPattern.MatchString(key) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci konfigurasi tidak valid.")
		}
		if len(value) > 2000 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai konfigurasi maksimal 2000 karakter.")
		}
		total += len(key) + len(value)
	}
	if total > 16<<10 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Konfigurasi integrasi terlalu besar.")
	}

	encrypted, err := crypt.Encrypt(ctx, config)
	if err != nil {
		return nil, err
	}

	existing, err := model.Query[models.SchoolIntegration]().
		WhereEq("school_id", schoolID).
		WhereEq("provider", provider).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		if err := model.Update(ctx, &existing, db.Values{"category": category, "config": encrypted}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.SchoolIntegration{
		SchoolID: schoolID,
		Provider: provider,
		Category: category,
		Config:   encrypted,
		Status:   models.IntegrationStatusDisabled,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Integrasi sudah terdaftar.")
		}

		return nil, err
	}

	return row, nil
}

// ReadIntegrationConfig decrypts one provider's configuration.
func ReadIntegrationConfig(ctx context.Context, provider string) (IntegrationConfig, error) {
	row, err := integrationRow(ctx, provider)
	if err != nil {
		return nil, err
	}

	config, err := crypt.Decrypt[IntegrationConfig](ctx, row.Config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// EnableIntegration activates a configured provider.
func EnableIntegration(ctx context.Context, provider string) (*models.SchoolIntegration, error) {
	row, err := integrationRow(ctx, provider)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, row, db.Values{"status": models.IntegrationStatusEnabled}); err != nil {
		return nil, err
	}

	return row, nil
}

// DisableIntegration deactivates a configured provider without dropping its
// configuration.
func DisableIntegration(ctx context.Context, provider string) error {
	row, err := integrationRow(ctx, provider)
	if err != nil {
		return err
	}

	return model.Update(ctx, row, db.Values{"status": models.IntegrationStatusDisabled})
}

// Integrations lists the school's integrations without their configuration.
func Integrations(ctx context.Context) ([]models.SchoolIntegration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.SchoolIntegration]().
		WhereEq("school_id", schoolID).
		OrderBy("provider").
		Get(ctx)
}

func integrationRow(ctx context.Context, provider string) (*models.SchoolIntegration, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.SchoolIntegration]().
		WhereEq("school_id", schoolID).
		WhereEq("provider", strings.TrimSpace(provider)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Integrasi tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
