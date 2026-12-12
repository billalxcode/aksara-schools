package platform_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

type communicationSettings struct {
	Channels []string `json:"channels"`
	Digest   bool     `json:"digest"`
}

func TestSetAndGetSetting(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	want := communicationSettings{Channels: []string{"in-app", "email"}, Digest: true}
	if err := platform.SetSetting(ctx, "communication", "channels", want); err != nil {
		t.Fatal(err)
	}

	got, err := platform.Setting(ctx, "communication", "channels", communicationSettings{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Channels, want.Channels) || got.Digest != want.Digest {
		t.Fatalf("setting = %+v, want %+v", got, want)
	}

	changed := communicationSettings{Channels: []string{"email"}}
	if err := platform.SetSetting(ctx, "communication", "channels", changed); err != nil {
		t.Fatal(err)
	}

	got, err = platform.Setting(ctx, "communication", "channels", communicationSettings{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Channels, changed.Channels) || got.Digest {
		t.Fatalf("setting = %+v, want the overwritten %+v", got, changed)
	}
}

func TestSettingFallsBack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	got, err := platform.Setting(ctx, "localization", "locale", "id")
	if err != nil || got != "id" {
		t.Fatalf("Setting() = (%q, %v), want (%q, nil)", got, err, "id")
	}
}

func TestSettingIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if err := platform.SetSetting(ctxA, "finance", "currency", "IDR"); err != nil {
		t.Fatal(err)
	}

	got, err := platform.Setting(ctxB, "finance", "currency", "USD")
	if err != nil || got != "USD" {
		t.Fatalf("Setting() on the other school = (%q, %v), want the fallback", got, err)
	}
}

func TestSettingRequiresTenant(t *testing.T) {
	if _, err := platform.Setting(context.Background(), "finance", "currency", "IDR"); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("Setting() error = %v, want ErrNoTenant", err)
	}
	if err := platform.SetSetting(context.Background(), "finance", "currency", "IDR"); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("SetSetting() error = %v, want ErrNoTenant", err)
	}
	if err := platform.DeleteSetting(context.Background(), "finance", "currency"); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("DeleteSetting() error = %v, want ErrNoTenant", err)
	}
}

func TestLockedSettingCannotChangeOrDelete(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row := platformmodels.SchoolSetting{
		SchoolID: school.ID,
		Group:    "security",
		Key:      "mfa_required",
		Value:    db.NewJSON[any](true),
		IsLocked: true,
	}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}

	if err := platform.SetSetting(ctx, "security", "mfa_required", false); !isStatus(err, 403) {
		t.Fatalf("SetSetting() error = %v, want 403", err)
	}
	if err := platform.DeleteSetting(ctx, "security", "mfa_required"); !isStatus(err, 403) {
		t.Fatalf("DeleteSetting() error = %v, want 403", err)
	}
}

func TestDeleteSettingRestoresFallback(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if err := platform.SetSetting(ctx, "localization", "locale", "en-US"); err != nil {
		t.Fatal(err)
	}
	if err := platform.DeleteSetting(ctx, "localization", "locale"); err != nil {
		t.Fatal(err)
	}

	got, err := platform.Setting(ctx, "localization", "locale", "id")
	if err != nil || got != "id" {
		t.Fatalf("Setting() = (%q, %v), want the fallback", got, err)
	}

	if err := platform.DeleteSetting(ctx, "localization", "locale"); err != nil {
		t.Fatalf("deleting a missing setting = %v, want a no-op", err)
	}
}

func TestSettingRejectsInvalidKey(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []struct{ group, key string }{
		{"Bad Group", "locale"},
		{"localization", "Bad-Key"},
		{"", "locale"},
		{"localization", ""},
	}

	for _, tc := range cases {
		if err := platform.SetSetting(ctx, tc.group, tc.key, "x"); !isStatus(err, 422) {
			t.Errorf("SetSetting(%q, %q) error = %v, want 422", tc.group, tc.key, err)
		}
		if err := platform.DeleteSetting(ctx, tc.group, tc.key); !isStatus(err, 422) {
			t.Errorf("DeleteSetting(%q, %q) error = %v, want 422", tc.group, tc.key, err)
		}
	}
}

func TestSchoolSettingIsUniquePerSchool(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row := platformmodels.SchoolSetting{SchoolID: school.ID, Group: "finance", Key: "currency", Value: db.NewJSON[any]("IDR")}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}

	duplicate := platformmodels.SchoolSetting{SchoolID: school.ID, Group: "finance", Key: "currency", Value: db.NewJSON[any]("USD")}
	if err := model.Create(ctx, &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate setting error = %v, want a unique violation", err)
	}
}

func TestUpdateSettingsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionSettingsUpdate)

	if allowed, err := auth.Can(ctx, policies.UpdateSettings(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.UpdateSettings(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}

	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	noPermission := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
	if allowed, err := auth.Can(noPermission, policies.UpdateSettings(&school)); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}
