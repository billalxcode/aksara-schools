package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/identity"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestProvisionedAdminReachesOwnProbe(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	result, err := identity.ProvisionSchool(client.Context(), identity.ProvisionSchoolInput{
		School: platform.CreateSchoolInput{Name: "SMA Negeri 1", Slug: "sman-1", Type: platformmodels.SchoolTypeSMA},
		Admin:  identity.ProvisionAdminInput{Name: "Budi", Email: "budi@example.com", Password: "rahasia-sekali"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Update(client.Context(), result.Admin, db.Values{"email_verified_at": time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}

	client.Post("https://sman-1.example.com/login", url.Values{
		"email":    {result.Admin.Email},
		"password": {"rahasia-sekali"},
	})

	client.Get("https://sman-1.example.com/account/school").
		AssertOK().
		AssertProp("school.id", result.School.ID).
		AssertProp("access.role.key", "school_admin")
}

func TestProvisionedAdminCannotReachAnotherSchool(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	result, err := identity.ProvisionSchool(client.Context(), identity.ProvisionSchoolInput{
		School: platform.CreateSchoolInput{Name: "SMA Negeri 1", Slug: "sman-1", Type: platformmodels.SchoolTypeSMA},
		Admin:  identity.ProvisionAdminInput{Name: "Budi", Email: "budi@example.com", Password: "rahasia-sekali"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Update(client.Context(), result.Admin, db.Values{"email_verified_at": time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	client.Post("https://sman-1.example.com/login", url.Values{
		"email":    {result.Admin.Email},
		"password": {"rahasia-sekali"},
	})

	newTenant(t, client, "lain.example.com")

	client.Get("https://lain.example.com/account/school").AssertForbidden()
}

func TestProvisionCommandRuns(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	client.Command("school:provision --name=SMAN1 --slug=sman-1 --type=sma --admin-name=Budi --admin-email=budi@example.com --admin-password=rahasia-sekali").
		AssertSuccessful().
		AssertErrorOutputContains("sman-1")
}
