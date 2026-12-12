package platform_test

import (
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestLocaleFallsBack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Locale = ""
	})
	ctx := platform.WithSchool(client.Context(), &school)

	if got := platform.Locale(ctx); got != platform.DefaultLocale {
		t.Fatalf("Locale() = %q, want %q", got, platform.DefaultLocale)
	}

	if err := model.Update(client.Context(), &school, map[string]any{"locale": "en"}); err != nil {
		t.Fatal(err)
	}
	if got := platform.Locale(ctx); got != "en" {
		t.Fatalf("Locale() = %q, want en", got)
	}
}

func TestLocationFallsBack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Timezone = ""
	})
	ctx := platform.WithSchool(client.Context(), &school)

	location, err := platform.Location(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if location.String() != platform.DefaultTimezone {
		t.Fatalf("Location() = %q, want %q", location, platform.DefaultTimezone)
	}
}

func TestLocationRejectsInvalidTimezone(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Timezone = "Mars/Olympus"
	})
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := platform.Location(ctx); err == nil {
		t.Fatal("Location() accepted an invalid timezone")
	}
}

func TestInTimezone(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Timezone = "Asia/Jakarta"
	})
	ctx := platform.WithSchool(client.Context(), &school)

	utc := time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC)
	local, err := platform.InTimezone(ctx, utc)
	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(2026, 1, 2, 0, 0, 0, 0, local.Location())
	if !local.Equal(want) {
		t.Fatalf("InTimezone() = %s, want %s", local, want)
	}
	if local.Day() != 2 {
		t.Fatalf("InTimezone() day = %d, want the next day in Jakarta", local.Day())
	}
}

func TestFormatDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.Timezone = "Asia/Jakarta"
	})
	ctx := platform.WithSchool(client.Context(), &school)

	utc := time.Date(2026, 1, 1, 17, 0, 0, 0, time.UTC)

	date, err := platform.FormatDate(ctx, utc)
	if err != nil {
		t.Fatal(err)
	}
	if date != "2026-01-02" {
		t.Fatalf("FormatDate() = %q, want %q", date, "2026-01-02")
	}

	stamp, err := platform.FormatDateTime(ctx, utc)
	if err != nil {
		t.Fatal(err)
	}
	if stamp != "2026-01-02 00:00:00" {
		t.Fatalf("FormatDateTime() = %q, want %q", stamp, "2026-01-02 00:00:00")
	}
}

func TestValidLocale(t *testing.T) {
	for _, locale := range []string{"id", "en", "id-ID", "eng"} {
		if !platform.ValidLocale(locale) {
			t.Errorf("ValidLocale(%q) = false, want true", locale)
		}
	}

	for _, locale := range []string{"", "ID", "id-id", "english!", "id_ID"} {
		if platform.ValidLocale(locale) {
			t.Errorf("ValidLocale(%q) = true, want false", locale)
		}
	}
}

func TestValidTimezone(t *testing.T) {
	if !platform.ValidTimezone("Asia/Jakarta") {
		t.Fatal("ValidTimezone(Asia/Jakarta) = false")
	}
	if platform.ValidTimezone("Mars/Olympus") {
		t.Fatal("ValidTimezone(Mars/Olympus) = true")
	}
}

func TestUpdateSchoolLocalization(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	updated, err := platform.UpdateSchoolLocalization(ctx, platform.LocalizationInput{
		Locale:   "  en-US  ",
		Timezone: " Asia/Makassar ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Locale != "en-US" || updated.Timezone != "Asia/Makassar" {
		t.Fatalf("school = (%q, %q), want trimmed values", updated.Locale, updated.Timezone)
	}

	stored, err := model.Query[platformmodels.School]().WhereEq("id", school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Locale != "en-US" || stored.Timezone != "Asia/Makassar" {
		t.Fatalf("stored = (%q, %q), want the updated values", stored.Locale, stored.Timezone)
	}
	if stored.Name != school.Name || stored.Slug != school.Slug {
		t.Fatalf("stored = %+v, want the other columns unchanged", stored)
	}
}

func TestUpdateSchoolLocalizationValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := map[string]platform.LocalizationInput{
		"invalid locale":   {Locale: "ID-id"},
		"invalid timezone": {Timezone: "Mars/Olympus"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := platform.UpdateSchoolLocalization(ctx, in); !isStatus(err, 422) {
				t.Fatalf("UpdateSchoolLocalization() error = %v, want 422", err)
			}
		})
	}
}

func TestUpdateSchoolLocalizationIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)

	if _, err := platform.UpdateSchoolLocalization(ctxA, platform.LocalizationInput{Locale: "en", Timezone: "Asia/Makassar"}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[platformmodels.School]().WhereEq("id", schoolB.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Locale != schoolB.Locale || stored.Timezone != schoolB.Timezone {
		t.Fatalf("school B = (%q, %q), want it untouched", stored.Locale, stored.Timezone)
	}
}

func TestUpdateLocalizationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionLocalizationUpdate)

	if allowed, err := auth.Can(ctx, policies.UpdateLocalization(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.UpdateLocalization(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
