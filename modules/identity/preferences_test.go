package identity_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/identity"
	identitymodels "app/modules/identity/models"
	testkit "app/tests"
)

func TestPreferencesDefault(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	preferences, err := identity.Preferences(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if preferences.FontScale != 100 || preferences.ReducedMotion || preferences.HighContrast {
		t.Fatalf("preferences = %+v, want the defaults", preferences)
	}

	count, err := model.Query[identitymodels.UserPreference]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rows = %d, want defaults not to be stored", count)
	}
}

func TestUpdatePreferences(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	updated, err := identity.UpdatePreferences(ctx, identity.PreferencesInput{
		ReducedMotion: true, HighContrast: true, FontScale: 150, ScreenReaderHints: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.FontScale != 150 || !updated.ReducedMotion {
		t.Fatalf("preferences = %+v, want the saved values", updated)
	}

	read, err := identity.Preferences(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if read.FontScale != 150 || !read.HighContrast {
		t.Fatalf("read = %+v, want the stored values", read)
	}
}

func TestUpdatePreferencesUpserts(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	if _, err := identity.UpdatePreferences(ctx, identity.PreferencesInput{FontScale: 120}); err != nil {
		t.Fatal(err)
	}
	if _, err := identity.UpdatePreferences(ctx, identity.PreferencesInput{FontScale: 180}); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[identitymodels.UserPreference]().WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}
}

func TestFontScaleValidates(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	for _, scale := range []int{99, 201} {
		if _, err := identity.UpdatePreferences(ctx, identity.PreferencesInput{FontScale: scale}); !isStatus(err, 422) {
			t.Errorf("scale %d error = %v, want 422", scale, err)
		}
	}
}

func TestPreferencesArePerUser(t *testing.T) {
	client := testkit.New(t)
	first := client.Create(corefactories.User)
	second := client.Create(corefactories.User)

	if _, err := identity.UpdatePreferences(auth.WithUser(client.Context(), &first), identity.PreferencesInput{FontScale: 150}); err != nil {
		t.Fatal(err)
	}

	secondPreferences, err := identity.Preferences(auth.WithUser(client.Context(), &second))
	if err != nil {
		t.Fatal(err)
	}
	if secondPreferences.FontScale != 100 {
		t.Fatalf("font scale = %d, want the second user's default 100", secondPreferences.FontScale)
	}
}

func TestPreferencesRequiresUser(t *testing.T) {
	client := testkit.New(t)
	var guest *appmodels.User
	ctx := auth.WithUser(client.Context(), guest)

	if _, err := identity.Preferences(ctx); !isStatus(err, 401) {
		t.Fatalf("error = %v, want 401", err)
	}
	if _, err := identity.UpdatePreferences(ctx, identity.PreferencesInput{FontScale: 100}); !isStatus(err, 401) {
		t.Fatalf("error = %v, want 401", err)
	}
}
