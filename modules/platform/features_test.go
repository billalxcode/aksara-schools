package platform_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestModuleEnabledDefaultsOff(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	enabled, err := platform.ModuleEnabled(ctx, "academics")
	if err != nil || enabled {
		t.Fatalf("ModuleEnabled() = (%v, %v), want (false, nil)", enabled, err)
	}
}

func TestEnableAndDisableModule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	module, err := platform.EnableModule(ctx, school.ID, "academics", "pilot")
	if err != nil {
		t.Fatal(err)
	}
	if module.Reason == nil || *module.Reason != "pilot" {
		t.Fatalf("reason = %v, want pilot", module.Reason)
	}

	if enabled, err := platform.ModuleEnabled(ctx, "academics"); err != nil || !enabled {
		t.Fatalf("ModuleEnabled() = (%v, %v), want (true, nil)", enabled, err)
	}

	if _, err := platform.DisableModule(ctx, school.ID, "academics", "pilot selesai"); err != nil {
		t.Fatal(err)
	}

	if enabled, err := platform.ModuleEnabled(ctx, "academics"); err != nil || enabled {
		t.Fatalf("ModuleEnabled() = (%v, %v), want (false, nil)", enabled, err)
	}

	count, err := model.Query[platformmodels.SchoolModule]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("module rows = %d, want the same row updated", count)
	}
}

func TestModuleIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.EnableModule(ctxA, schoolA.ID, "academics", ""); err != nil {
		t.Fatal(err)
	}

	if enabled, err := platform.ModuleEnabled(ctxB, "academics"); err != nil || enabled {
		t.Fatalf("ModuleEnabled() on another school = (%v, %v), want (false, nil)", enabled, err)
	}
}

func TestModuleUniquePerSchool(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	existing := client.Create(platformfactories.SchoolModule.For("school", school))

	duplicate := platformmodels.SchoolModule{SchoolID: school.ID, ModuleKey: existing.ModuleKey, Status: platformmodels.ModuleStatusEnabled}
	if err := model.Create(client.Context(), &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate module error = %v, want a unique violation", err)
	}
}

func TestModuleEnabledRequiresTenant(t *testing.T) {
	if _, err := platform.ModuleEnabled(context.Background(), "academics"); err == nil {
		t.Fatal("ModuleEnabled() without a tenant returned no error")
	}
}

func TestFeatureEnabledDefaultsOff(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam")
	if err != nil || enabled {
		t.Fatalf("FeatureEnabled() = (%v, %v), want (false, nil)", enabled, err)
	}
}

func TestPlatformKillSwitchWins(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	client.Create(platformfactories.FeatureFlag.State(platformfactories.Disabled), func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
	})
	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.SchoolID = &school.ID
	})

	if enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam"); err != nil || enabled {
		t.Fatalf("FeatureEnabled() = (%v, %v), want the platform kill switch to win", enabled, err)
	}
}

func TestSchoolCanRestrict(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
	})
	client.Create(platformfactories.FeatureFlag.State(platformfactories.Disabled), func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.SchoolID = &school.ID
	})

	if enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam"); err != nil || enabled {
		t.Fatalf("FeatureEnabled() = (%v, %v), want the school restriction to win", enabled, err)
	}
}

func TestSchoolCannotWiden(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.SchoolID = &school.ID
	})

	if enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam"); err != nil || enabled {
		t.Fatalf("FeatureEnabled() = (%v, %v), want a school override alone to stay off", enabled, err)
	}
}

func TestRolloutPercent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	flag, err := platform.SetFeatureFlag(client.Context(), nil, "learning.online_exam", true, 0)
	if err != nil {
		t.Fatal(err)
	}

	if enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam"); err != nil || enabled {
		t.Fatalf("rollout 0 = (%v, %v), want off", enabled, err)
	}

	if err := model.Update(client.Context(), flag, db.Values{"rollout_percent": 100}); err != nil {
		t.Fatal(err)
	}
	if enabled, err := platform.FeatureEnabled(ctx, "learning.online_exam"); err != nil || !enabled {
		t.Fatalf("rollout 100 = (%v, %v), want on", enabled, err)
	}

	if err := model.Update(client.Context(), flag, db.Values{"rollout_percent": 50}); err != nil {
		t.Fatal(err)
	}
	first, err := platform.FeatureEnabled(ctx, "learning.online_exam")
	if err != nil {
		t.Fatal(err)
	}
	second, err := platform.FeatureEnabled(ctx, "learning.online_exam")
	if err != nil || first != second {
		t.Fatalf("rollout is unstable: %v then %v", first, second)
	}
}

func TestFeatureRolloutUsesMinimum(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.RolloutPercent = 50
	})
	withoutOverride, err := platform.FeatureEnabled(ctx, "learning.online_exam")
	if err != nil {
		t.Fatal(err)
	}

	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.SchoolID = &school.ID
		flag.RolloutPercent = 100
	})
	withOverride, err := platform.FeatureEnabled(ctx, "learning.online_exam")
	if err != nil {
		t.Fatal(err)
	}

	if withOverride != withoutOverride {
		t.Fatalf("school override widened rollout: %v became %v", withoutOverride, withOverride)
	}
}

func TestSetFeatureFlagValidates(t *testing.T) {
	client := testkit.New(t)
	ctx := client.Context()

	cases := []struct {
		name     string
		schoolID *int64
		key      string
		rollout  int
		status   int
	}{
		{"invalid key", nil, "Bad Key", 100, http.StatusUnprocessableEntity},
		{"rollout above 100", nil, "learning.online_exam", 101, http.StatusUnprocessableEntity},
		{"rollout below 0", nil, "learning.online_exam", -1, http.StatusUnprocessableEntity},
		{"unknown school", new(int64), "learning.online_exam", 100, http.StatusNotFound},
	}

	*cases[3].schoolID = 999999
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := platform.SetFeatureFlag(ctx, tc.schoolID, tc.key, true, tc.rollout); !isStatus(err, tc.status) {
				t.Fatalf("SetFeatureFlag() error = %v, want %d", err, tc.status)
			}
		})
	}

	if _, err := platform.SetFeatureFlag(ctx, nil, "learning.online_exam", true, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.SetFeatureFlag(ctx, nil, "learning.online_exam", false, 0); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[platformmodels.FeatureFlag]().WhereNull("school_id").WhereEq("key", "learning.online_exam").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("platform flag rows = %d, want the same row updated", count)
	}

}

func TestRequireModuleMiddleware(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	handle := func() int {
		request := web.NewRequest(httptest.NewRequest(http.MethodGet, "https://demo.example.com/", nil)).WithContext(ctx)

		return status((platform.RequireModule{Key: "academics"}).Handle(request, func(*web.Request) *web.Response {
			return web.NoContent()
		}))
	}

	if got := handle(); got != http.StatusForbidden {
		t.Fatalf("disabled module status = %d, want 403", got)
	}

	if _, err := platform.EnableModule(ctx, school.ID, "academics", ""); err != nil {
		t.Fatal(err)
	}
	if got := handle(); got != http.StatusNoContent {
		t.Fatalf("enabled module status = %d, want 204", got)
	}
}

func TestRequireFeatureMiddleware(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	handle := func() int {
		request := web.NewRequest(httptest.NewRequest(http.MethodGet, "https://demo.example.com/", nil)).WithContext(ctx)

		return status((platform.RequireFeature{Key: "learning.online_exam"}).Handle(request, func(*web.Request) *web.Response {
			return web.NoContent()
		}))
	}

	if got := handle(); got != http.StatusForbidden {
		t.Fatalf("disabled feature status = %d, want 403", got)
	}

	if _, err := platform.SetFeatureFlag(ctx, nil, "learning.online_exam", true, 100); err != nil {
		t.Fatal(err)
	}
	if got := handle(); got != http.StatusNoContent {
		t.Fatalf("enabled feature status = %d, want 204", got)
	}
}

func TestFeatureOverrideIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
	})
	client.Create(platformfactories.FeatureFlag, func(flag *platformmodels.FeatureFlag) {
		flag.Key = "learning.online_exam"
		flag.SchoolID = &schoolA.ID
		flag.RolloutPercent = 0
	})

	if enabled, err := platform.FeatureEnabled(ctxA, "learning.online_exam"); err != nil || enabled {
		t.Fatalf("school A = (%v, %v), want its override to disable the feature", enabled, err)
	}
	if enabled, err := platform.FeatureEnabled(ctxB, "learning.online_exam"); err != nil || !enabled {
		t.Fatalf("school B = (%v, %v), want the platform default", enabled, err)
	}
}
