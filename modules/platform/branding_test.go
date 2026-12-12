package platform_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/auth"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestBrandingFallsBack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	view, err := platform.Branding(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if view.SchoolName != school.Name || view.DisplayName != school.Name {
		t.Fatalf("view = %+v, want the school name as fallback", view)
	}
	if view.Theme != platform.DefaultTheme {
		t.Fatalf("theme = %q, want %q", view.Theme, platform.DefaultTheme)
	}
	if view.Tagline != nil || view.Motto != nil {
		t.Fatalf("view = %+v, want no tagline or motto", view)
	}
}

func TestUpdateBranding(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := platform.UpdateBranding(ctx, platform.BrandingInput{
		DisplayName: "  SMAN Satu  ",
		Tagline:     "  Belajar bersama  ",
		Motto:       "Bersama",
		Theme:       "warm",
	}); err != nil {
		t.Fatal(err)
	}

	view, err := platform.Branding(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if view.DisplayName != "SMAN Satu" {
		t.Fatalf("display name = %q, want it trimmed", view.DisplayName)
	}
	if view.Tagline == nil || *view.Tagline != "Belajar bersama" {
		t.Fatalf("tagline = %v, want it trimmed", view.Tagline)
	}
	if view.Theme != "warm" {
		t.Fatalf("theme = %q, want warm", view.Theme)
	}
}

func TestUpdateBrandingClearsOptional(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := platform.UpdateBranding(ctx, platform.BrandingInput{DisplayName: "SMAN Satu", Tagline: "A", Motto: "B"}); err != nil {
		t.Fatal(err)
	}

	if _, err := platform.UpdateBranding(ctx, platform.BrandingInput{}); err != nil {
		t.Fatal(err)
	}

	view, err := platform.Branding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if view.DisplayName != school.Name || view.Tagline != nil || view.Motto != nil {
		t.Fatalf("view = %+v, want cleared fields and the school name fallback", view)
	}
	if view.Theme != platform.DefaultTheme {
		t.Fatalf("theme = %q, want %q", view.Theme, platform.DefaultTheme)
	}
}

func TestUpdateBrandingValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	long := make([]byte, 151)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]platform.BrandingInput{
		"invalid theme": {Theme: "Warm Theme"},
		"long theme":    {Theme: strings.Repeat("a", 41)},
		"long tagline":  {Tagline: string(long)},
		"long motto":    {Motto: string(long)},
		"long name":     {DisplayName: string(long)},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := platform.UpdateBranding(ctx, in); !isStatus(err, 422) {
				t.Fatalf("UpdateBranding() error = %v, want 422", err)
			}
		})
	}
}

func TestUpdateBrandingRequiresTenant(t *testing.T) {
	if _, err := platform.UpdateBranding(context.Background(), platform.BrandingInput{}); err == nil {
		t.Fatal("UpdateBranding() without a tenant returned no error")
	}
}

func TestBrandingIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.UpdateBranding(ctxA, platform.BrandingInput{DisplayName: "Sekolah A"}); err != nil {
		t.Fatal(err)
	}

	view, err := platform.Branding(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if view.DisplayName != schoolB.Name {
		t.Fatalf("display name = %q, want school B's fallback", view.DisplayName)
	}
}

func TestUpdateBrandingPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionBrandingUpdate)

	if allowed, err := auth.Can(ctx, policies.UpdateBranding(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.UpdateBranding(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
