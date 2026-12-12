package feature_test

import (
	"testing"

	"go.laravel.com/model"

	corefactories "app/database/factories"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestGrantPlatformAdmin(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)

	client.Command("platform:admin --email=" + user.Email + " --role=admin").AssertSuccessful()

	admin, err := model.Query[platformmodels.PlatformAdmin]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != platformmodels.PlatformRoleAdmin || !admin.IsActive {
		t.Fatalf("admin = %+v, want an active admin", admin)
	}
}

func TestRevokePlatformAdmin(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	client.Create(platformfactories.PlatformAdmin.For("user", user))

	client.Command("platform:admin --email=" + user.Email + " --revoke").AssertSuccessful()

	admin, err := model.Query[platformmodels.PlatformAdmin]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if admin.IsActive {
		t.Fatalf("admin = %+v, want it inactive", admin)
	}
}

func TestGrantUnknownUserFails(t *testing.T) {
	client := testkit.New(t)

	client.Command("platform:admin --email=missing@example.com --role=admin").AssertFailed()
}
