package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestSettingsPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/settings").
		AssertRedirect("/login")
}

func TestSettingsIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/settings").
		AssertOK().
		AssertInertia("School/Admin/Settings/Index").
		AssertProp("tab", "profile")
}

func TestSchoolProfileCanBeUpdated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).WithoutRedirects().
		Put("https://demo.example.com/school/settings/profile", url.Values{
			"name":       {"SMA Demo Baru"},
			"short_name": {"SMADB"},
			"npsn":       {"12345678"},
			"phone":      {"0812-3456"},
			"email":      {"sekolah@example.com"},
		}).
		AssertStatus(302)

	stored, err := model.Query[platformmodels.School]().WhereEq("id", tenant.school.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "SMA Demo Baru" {
		t.Fatalf("name = %q, want SMA Demo Baru", stored.Name)
	}
	if stored.NPSN == nil || *stored.NPSN != "12345678" {
		t.Fatalf("npsn = %v, want 12345678", stored.NPSN)
	}
}

func TestSchoolProfileValidatesName(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).WithoutRedirects().
		Put("https://demo.example.com/school/settings/profile", url.Values{"name": {" "}}).
		AssertStatus(302)
}

func TestBrandingCanBeUpdated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).WithoutRedirects().
		Put("https://demo.example.com/school/settings/branding", url.Values{
			"display_name": {"SMA Demo"},
			"tagline":      {"Belajar bersama"},
			"motto":        {"Bersama"},
			"theme":        {"warm"},
		}).
		AssertStatus(302)

	stored, err := model.Query[platformmodels.SchoolBranding]().WhereEq("school_id", tenant.school.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.DisplayName == nil || *stored.DisplayName != "SMA Demo" {
		t.Fatalf("display name = %v, want SMA Demo", stored.DisplayName)
	}
	if stored.Theme != "warm" {
		t.Fatalf("theme = %q, want warm", stored.Theme)
	}
}

func TestModuleCanBeToggled(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/settings/modules/academics/toggle", nil).
		AssertOK()

	stored, err := model.Query[platformmodels.SchoolModule]().WhereEq("school_id", tenant.school.ID).WhereEq("module_key", "academics").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != platformmodels.ModuleStatusEnabled {
		t.Fatalf("status = %q, want enabled", stored.Status)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/settings/modules/academics/toggle", nil).
		AssertOK()

	stored, err = model.Query[platformmodels.SchoolModule]().WhereEq("school_id", tenant.school.ID).WhereEq("module_key", "academics").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != platformmodels.ModuleStatusDisabled {
		t.Fatalf("status = %q, want disabled", stored.Status)
	}
}

func TestRequiredModuleCannotBeToggled(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/settings/modules/platform/toggle", nil).
		AssertOK()

	count, err := model.Query[platformmodels.SchoolModule]().WhereEq("school_id", tenant.school.ID).WhereEq("module_key", "platform").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("rows = %d, want no activation row for a required module", count)
	}
}
