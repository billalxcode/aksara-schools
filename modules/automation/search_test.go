package automation_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestIndexDocument(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	document, err := automation.IndexDocument(ctx, automation.SearchEntry{
		EntityType: "student",
		EntityID:   "S-1",
		Title:      "Rapor Matematika",
		Content:    "Nilai semester ganjil",
		Metadata:   map[string]any{"password": "rahasia", "city": "Bandung"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if document.SchoolID != school.ID {
		t.Fatalf("school = %d, want %d", document.SchoolID, school.ID)
	}
	metadata, ok := document.Metadata.V.(map[string]any)
	if !ok || metadata["password"] != "[REDACTED]" || metadata["city"] != "Bandung" {
		t.Fatalf("metadata = %+v, want the password redacted", document.Metadata.V)
	}
}

func TestIndexDocumentUpdates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	entry := automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Lama", Content: "Isi lama"}
	first, err := automation.IndexDocument(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}

	entry.Title = "Baru"
	entry.Content = "Isi baru"
	second, err := automation.IndexDocument(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}

	if first.ID != second.ID || second.Title != "Baru" {
		t.Fatalf("second = %+v, want the same row updated", second)
	}

	count, err := model.Query[automationmodels.SearchDocument]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("documents = %d, want 1", count)
	}
}

func TestRemoveDocument(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := automation.IndexDocument(ctx, automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Rapor", Content: "Isi"}); err != nil {
		t.Fatal(err)
	}

	if err := automation.RemoveDocument(ctx, "student", "S-1"); err != nil {
		t.Fatal(err)
	}
	if err := automation.RemoveDocument(ctx, "student", "S-1"); err != nil {
		t.Fatalf("removing a missing document = %v, want a no-op", err)
	}

	count, err := model.Query[automationmodels.SearchDocument]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("documents = %d, want 0", count)
	}
}

func TestSearchFindsTerm(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, entry := range []automation.SearchEntry{
		{EntityType: "student", EntityID: "S-1", Title: "Rapor Matematika", Content: "Nilai semester ganjil"},
		{EntityType: "student", EntityID: "S-2", Title: "Jadwal Fisika", Content: "Kelas sepuluh"},
	} {
		if _, err := automation.IndexDocument(ctx, entry); err != nil {
			t.Fatal(err)
		}
	}

	cases := map[string]string{
		"Matematika": "title match",
		"semester":   "content match",
		"Fisika":     "second document",
	}
	for term, reason := range cases {
		rows, err := automation.Search(ctx, term, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 {
			t.Fatalf("Search(%q) = %d rows, want 1 (%s)", term, len(rows), reason)
		}
	}
}

func TestSearchIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := automation.IndexDocument(ctxA, automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Rapor Matematika", Content: "Isi"}); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.IndexDocument(ctxB, automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Rapor Matematika", Content: "Isi"}); err != nil {
		t.Fatal(err)
	}

	rows, err := automation.Search(ctxA, "Matematika", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SchoolID != schoolA.ID {
		t.Fatalf("rows = %+v, want only school A", rows)
	}
}

func TestSearchFiltersByPermission(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := automation.IndexDocument(ctx, automation.SearchEntry{
		EntityType:         "grade",
		EntityID:           "G-1",
		Title:              "Nilai Matematika",
		Content:            "Rapor semester",
		RequiredPermission: "academics.grades.view",
	}); err != nil {
		t.Fatal(err)
	}

	membership := schoolMember(t, client, school)

	rows, err := automation.Search(identity.WithMembership(ctx, &membership), "Matematika", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %d, want the permission-filtered document hidden", len(rows))
	}

	grantPermission(t, client, school, &membership, "academics.grades.view")

	rows, err = automation.Search(identity.WithMembership(ctx, &membership), "Matematika", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want the permitted document", len(rows))
	}
}

func TestSearchRequiresTerm(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, term := range []string{"", "a", strings.Repeat("a", 201)} {
		if _, err := automation.Search(ctx, term, 0); err == nil {
			t.Errorf("Search(%q) returned no error", term)
		}
	}
}

func TestSearchLimit(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, id := range []string{"S-1", "S-2", "S-3"} {
		if _, err := automation.IndexDocument(ctx, automation.SearchEntry{EntityType: "student", EntityID: id, Title: "Sekolah", Content: "Sekolah dasar"}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := automation.Search(ctx, "Sekolah", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("limited rows = %d, want 1", len(rows))
	}

	all, err := automation.Search(ctx, "Sekolah", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("rows = %d, want 3", len(all))
	}
}

func TestIndexValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Rapor", Content: "Isi"}
	cases := map[string]func(*automation.SearchEntry){
		"invalid entity type": func(entry *automation.SearchEntry) { entry.EntityType = "Student" },
		"invalid entity id":   func(entry *automation.SearchEntry) { entry.EntityID = "S 1" },
		"empty title":         func(entry *automation.SearchEntry) { entry.Title = " " },
		"empty content":       func(entry *automation.SearchEntry) { entry.Content = " " },
		"invalid permission":  func(entry *automation.SearchEntry) { entry.RequiredPermission = "Bad Key" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			entry := valid
			change(&entry)

			if _, err := automation.IndexDocument(ctx, entry); err == nil {
				t.Fatal("IndexDocument() accepted invalid input")
			}
		})
	}
}

func TestUniquePerEntity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	document, err := automation.IndexDocument(ctx, automation.SearchEntry{EntityType: "student", EntityID: "S-1", Title: "Rapor", Content: "Isi"})
	if err != nil {
		t.Fatal(err)
	}

	duplicate := automationmodels.SearchDocument{
		SchoolID:   school.ID,
		EntityType: document.EntityType,
		EntityID:   document.EntityID,
		Title:      "Duplikat",
		Content:    "Isi",
	}
	if err := model.Create(ctx, &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate document error = %v, want a unique violation", err)
	}
}

func schoolMember(t *testing.T, client *laraveltest.Client, school platformmodels.School) identitymodels.SchoolMembership {
	t.Helper()

	user := client.Create(corefactories.User)

	return client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
}

func grantPermission(t *testing.T, client *laraveltest.Client, school platformmodels.School, membership *identitymodels.SchoolMembership, key string) {
	t.Helper()

	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership.RoleID = &role.ID
}
