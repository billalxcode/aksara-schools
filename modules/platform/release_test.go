package platform_test

import (
	"context"
	"strings"
	"testing"

	"app/modules/platform"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestCreateRelease(t *testing.T) {
	client := testkit.New(t)

	release, err := platform.CreateRelease(client.Context(), platform.ReleaseInput{
		Version: " 1.2.0 ", Title: "  Rilis Agustus  ", Notes: "  Catatan  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if release.Version != "1.2.0" || release.Title != "Rilis Agustus" {
		t.Fatalf("release = %+v, want the trimmed values", release)
	}
	if release.Status != platformmodels.ReleaseDraft || release.ReleasedAt != nil {
		t.Fatalf("release = %+v, want a draft without a release time", release)
	}
}

func TestReleaseValidates(t *testing.T) {
	client := testkit.New(t)

	cases := []platform.ReleaseInput{
		{Version: "1 2", Title: "Rilis"},
		{Version: "", Title: "Rilis"},
		{Version: "1.2.0", Title: " "},
		{Version: "1.2.0", Title: "Rilis", Notes: strings.Repeat("a", 20001)},
	}
	for _, in := range cases {
		if _, err := platform.CreateRelease(client.Context(), in); !isStatus(err, 422) {
			t.Errorf("CreateRelease(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestReleaseDuplicateVersion(t *testing.T) {
	client := testkit.New(t)

	in := platform.ReleaseInput{Version: "1.2.0", Title: "Rilis"}
	if _, err := platform.CreateRelease(client.Context(), in); err != nil {
		t.Fatal(err)
	}
	in.Title = "Rilis Lain"
	if _, err := platform.CreateRelease(client.Context(), in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestPublishRelease(t *testing.T) {
	client := testkit.New(t)
	release := releaseIn(t, client, "1.2.0")

	published, err := platform.PublishRelease(client.Context(), release.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != platformmodels.ReleasePublished || published.ReleasedAt == nil {
		t.Fatalf("release = %+v, want published with a time", published)
	}

	if _, err := platform.PublishRelease(client.Context(), release.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestReleasesListsPublished(t *testing.T) {
	client := testkit.New(t)
	first := releaseIn(t, client, "1.1.0")
	second := releaseIn(t, client, "1.2.0")

	rows, err := platform.Releases(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %d, want drafts hidden", len(rows))
	}

	for _, release := range []platformmodels.Release{first, second} {
		if _, err := platform.PublishRelease(client.Context(), release.ID); err != nil {
			t.Fatal(err)
		}
	}

	rows, err = platform.Releases(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != second.ID {
		t.Fatalf("rows = %+v, want the newest release first", rows)
	}
}

func TestReleaseDetailHidesDraft(t *testing.T) {
	client := testkit.New(t)
	release := releaseIn(t, client, "1.2.0")

	if _, err := platform.Release(client.Context(), release.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}

	if _, err := platform.PublishRelease(client.Context(), release.ID); err != nil {
		t.Fatal(err)
	}

	detail, err := platform.Release(client.Context(), release.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Version != "1.2.0" {
		t.Fatalf("version = %q, want 1.2.0", detail.Version)
	}
}

func releaseIn(t *testing.T, client interface {
	Context() context.Context
}, version string) platformmodels.Release {
	t.Helper()

	release, err := platform.CreateRelease(client.Context(), platform.ReleaseInput{Version: version, Title: "Rilis " + version})
	if err != nil {
		t.Fatal(err)
	}

	return *release
}
