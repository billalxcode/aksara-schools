package automation_test

import (
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/identity"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestSaveAndReadIntegration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{
		"client_id":     "abc",
		"client_secret": "s3cret",
	})
	if err != nil {
		t.Fatal(err)
	}

	if row.Status != automationmodels.IntegrationStatusDisabled {
		t.Fatalf("status = %q, want disabled for a new integration", row.Status)
	}

	config, err := automation.ReadIntegrationConfig(ctx, "google_workspace")
	if err != nil {
		t.Fatal(err)
	}
	if config["client_secret"] != "s3cret" || config["client_id"] != "abc" {
		t.Fatalf("config = %+v, want the saved values", config)
	}
}

func TestIntegrationConfigIsEncrypted(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{"client_secret": "s3cret"})
	if err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[automationmodels.SchoolIntegration]().WhereEq("id", row.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored.Config, "s3cret") {
		t.Fatal("the configuration is stored in plain text")
	}

	decrypted, err := crypt.Decrypt[automation.IntegrationConfig](ctx, stored.Config)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted["client_secret"] != "s3cret" {
		t.Fatalf("decrypted = %+v, want the secret", decrypted)
	}
}

func TestIntegrationsHideConfig(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{"client_secret": "s3cret"}); err != nil {
		t.Fatal(err)
	}

	rows, err := automation.Integrations(ctx)
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "s3cret") {
		t.Fatalf("serialized integrations leak the secret: %s", data)
	}
}

func TestSaveIntegrationUpdates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	first, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{"client_secret": "old"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := automation.EnableIntegration(ctx, "google_workspace"); err != nil {
		t.Fatal(err)
	}

	second, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{"client_secret": "new"})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("rows = %d then %d, want the same row updated", first.ID, second.ID)
	}

	count, err := model.Query[automationmodels.SchoolIntegration]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}

	stored, err := model.Query[automationmodels.SchoolIntegration]().WhereEq("id", first.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != automationmodels.IntegrationStatusEnabled {
		t.Fatalf("status = %q, want the enabled state preserved", stored.Status)
	}
}

func TestIntegrationIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := automation.SaveIntegration(ctxA, "google_workspace", "identity", automation.IntegrationConfig{"client_secret": "s3cret"}); err != nil {
		t.Fatal(err)
	}

	if _, err := automation.ReadIntegrationConfig(ctxB, "google_workspace"); !isErrorStatus(err, 404) {
		t.Fatalf("cross-school read error = %v, want 404", err)
	}

	rows, err := automation.Integrations(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestEnableAndDisableIntegration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := automation.SaveIntegration(ctx, "google_workspace", "identity", automation.IntegrationConfig{"client_id": "abc"}); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.EnableIntegration(ctx, "google_workspace"); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[automationmodels.SchoolIntegration]().WhereEq("provider", "google_workspace").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != automationmodels.IntegrationStatusEnabled {
		t.Fatalf("status = %q, want enabled", stored.Status)
	}

	if err := automation.DisableIntegration(ctx, "google_workspace"); err != nil {
		t.Fatal(err)
	}
	stored, err = model.Query[automationmodels.SchoolIntegration]().WhereEq("provider", "google_workspace").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != automationmodels.IntegrationStatusDisabled {
		t.Fatalf("status = %q, want disabled", stored.Status)
	}
}

func TestIntegrationActionsRequireExistingProvider(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := automation.ReadIntegrationConfig(ctx, "missing"); !isErrorStatus(err, 404) {
		t.Fatalf("read error = %v, want 404", err)
	}
	if _, err := automation.EnableIntegration(ctx, "missing"); !isErrorStatus(err, 404) {
		t.Fatalf("enable error = %v, want 404", err)
	}
	if err := automation.DisableIntegration(ctx, "missing"); !isErrorStatus(err, 404) {
		t.Fatalf("disable error = %v, want 404", err)
	}
}

func TestSaveIntegrationValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	valid := automation.IntegrationConfig{"client_id": "abc"}

	if _, err := automation.SaveIntegration(ctx, "Google", "identity", valid); !isErrorStatus(err, 422) {
		t.Fatalf("invalid provider error = %v, want 422", err)
	}
	if _, err := automation.SaveIntegration(ctx, "google", "Identity", valid); !isErrorStatus(err, 422) {
		t.Fatalf("invalid category error = %v, want 422", err)
	}
	if _, err := automation.SaveIntegration(ctx, "google", "identity", nil); !isErrorStatus(err, 422) {
		t.Fatalf("empty config error = %v, want 422", err)
	}
	if _, err := automation.SaveIntegration(ctx, "google", "identity", automation.IntegrationConfig{"Bad Key": "x"}); !isErrorStatus(err, 422) {
		t.Fatalf("invalid key error = %v, want 422", err)
	}
	if _, err := automation.SaveIntegration(ctx, "google", "identity", automation.IntegrationConfig{"key": strings.Repeat("a", 2001)}); !isErrorStatus(err, 422) {
		t.Fatalf("long value error = %v, want 422", err)
	}
	big := automation.IntegrationConfig{}
	for _, key := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		big[key] = strings.Repeat("x", 2000)
	}
	if _, err := automation.SaveIntegration(ctx, "google", "identity", big); !isErrorStatus(err, 422) {
		t.Fatalf("oversized config error = %v, want 422", err)
	}
}

func TestManageIntegrationsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)

	membership := schoolMember(t, client, school)
	grantPermission(t, client, school, &membership, automation.PermissionIntegrationsManage)
	user := userOf(t, client, membership.UserID)
	ctx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)

	if allowed, err := auth.Can(ctx, policies.ManageIntegrations(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageIntegrations(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}

	plainMembership := schoolMember(t, client, school)
	plainUser := userOf(t, client, plainMembership.UserID)
	plainCtx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &plainMembership), &plainUser)
	if allowed, err := auth.Can(plainCtx, policies.ManageIntegrations(&school)); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}

func userOf(t *testing.T, client *laraveltest.Client, id int64) appmodels.User {
	t.Helper()

	user, err := model.Query[appmodels.User]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func isErrorStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
