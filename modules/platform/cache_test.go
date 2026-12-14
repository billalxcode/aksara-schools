package platform_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestCachedComputesOnce(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	calls := 0
	compute := func(context.Context) (string, error) {
		calls++

		return "value", nil
	}

	for range 2 {
		value, err := platform.Cached(ctx, "dashboard", time.Minute, compute)
		if err != nil || value != "value" {
			t.Fatalf("Cached() = (%q, %v), want (value, nil)", value, err)
		}
	}
	if calls != 1 {
		t.Fatalf("compute calls = %d, want 1", calls)
	}
}

func TestCachedIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	valueA, err := platform.Cached(ctxA, "profile", time.Minute, func(context.Context) (string, error) { return "A", nil })
	if err != nil || valueA != "A" {
		t.Fatalf("A = (%q, %v)", valueA, err)
	}
	valueB, err := platform.Cached(ctxB, "profile", time.Minute, func(context.Context) (string, error) { return "B", nil })
	if err != nil || valueB != "B" {
		t.Fatalf("B = (%q, %v)", valueB, err)
	}

	againA, err := platform.Cached(ctxA, "profile", time.Minute, func(context.Context) (string, error) { return "changed", nil })
	if err != nil || againA != "A" {
		t.Fatalf("A again = (%q, %v), want the cached A", againA, err)
	}
}

func TestCachedPlatformNamespace(t *testing.T) {
	client := testkit.New(t)

	calls := 0
	compute := func(context.Context) (int, error) {
		calls++

		return calls, nil
	}

	first, err := platform.Cached(client.Context(), "stats", time.Minute, compute)
	if err != nil {
		t.Fatal(err)
	}
	second, err := platform.Cached(client.Context(), "stats", time.Minute, compute)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || calls != 1 {
		t.Fatalf("values = %d then %d with %d calls, want one cached value", first, second, calls)
	}
}

func TestForgetCached(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	calls := 0
	compute := func(context.Context) (int, error) {
		calls++

		return calls, nil
	}

	if _, err := platform.Cached(ctx, "counter", time.Minute, compute); err != nil {
		t.Fatal(err)
	}
	if err := platform.ForgetCached(ctx, "counter"); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.Cached(ctx, "counter", time.Minute, compute); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 after forgetting", calls)
	}
}

func TestCachedDoesNotCacheErrors(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	calls := 0
	compute := func(context.Context) (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("boom")
		}

		return "ok", nil
	}

	if _, err := platform.Cached(ctx, "flaky", time.Minute, compute); err == nil {
		t.Fatal("the first call hid the error")
	}
	value, err := platform.Cached(ctx, "flaky", time.Minute, compute)
	if err != nil || value != "ok" {
		t.Fatalf("second = (%q, %v), want the recomputed value", value, err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestCachedValidates(t *testing.T) {
	client := testkit.New(t)

	if _, err := platform.Cached(client.Context(), " ", time.Minute, func(context.Context) (int, error) { return 0, nil }); !isStatus(err, 422) {
		t.Fatalf("empty key error = %v, want 422", err)
	}
	if _, err := platform.Cached(client.Context(), "key", 0, func(context.Context) (int, error) { return 0, nil }); !isStatus(err, 422) {
		t.Fatalf("zero ttl error = %v, want 422", err)
	}
}
