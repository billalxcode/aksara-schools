package platform_test

import (
	"context"
	"errors"
	"testing"

	"app/modules/platform"
	"app/modules/platform/models"
)

func TestWithSchoolContext(t *testing.T) {
	school := &models.School{ID: 42, Name: "SMA Negeri 1", Slug: "sman-1"}
	ctx := platform.WithSchool(context.Background(), school)

	got, ok := platform.SchoolFrom(ctx)
	if !ok || got != school {
		t.Fatalf("SchoolFrom() = (%v, %v), want the attached school", got, ok)
	}

	id, err := platform.SchoolID(ctx)
	if err != nil || id != 42 {
		t.Fatalf("SchoolID() = (%d, %v), want (42, nil)", id, err)
	}
}

func TestMissingSchoolContext(t *testing.T) {
	if _, ok := platform.SchoolFrom(context.Background()); ok {
		t.Fatal("SchoolFrom() reported a school on an empty context")
	}

	if _, err := platform.SchoolID(context.Background()); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("SchoolID() error = %v, want ErrNoTenant", err)
	}

	if _, err := platform.RequireSchool(context.Background()); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("RequireSchool() error = %v, want ErrNoTenant", err)
	}
}

func TestCacheKeyAndStoragePath(t *testing.T) {
	school := &models.School{ID: 7}
	ctx := platform.WithSchool(context.Background(), school)

	key, err := platform.CacheKey(ctx, "dashboard", "stats")
	if err != nil {
		t.Fatal(err)
	}
	if key != "school:7:dashboard:stats" {
		t.Fatalf("CacheKey() = %q, want %q", key, "school:7:dashboard:stats")
	}

	path, err := platform.StoragePath(ctx, "avatars", "user.png")
	if err != nil {
		t.Fatal(err)
	}
	if path != "schools/7/avatars/user.png" {
		t.Fatalf("StoragePath() = %q, want %q", path, "schools/7/avatars/user.png")
	}
}

func TestNamespacedKeysNeedTenant(t *testing.T) {
	if _, err := platform.CacheKey(context.Background(), "dashboard"); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("CacheKey() error = %v, want ErrNoTenant", err)
	}

	if _, err := platform.StoragePath(context.Background(), "avatars"); !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("StoragePath() error = %v, want ErrNoTenant", err)
	}
}
