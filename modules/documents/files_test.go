package documents_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/documents"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestStoreFile(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	content := []byte("isi pdf")

	file, err := documents.StoreFile(ctx, documents.FileInput{
		OriginalName: "Invoice.PDF",
		MimeType:     "Application/PDF",
		Category:     "invoice",
		Content:      content,
	})
	if err != nil {
		t.Fatal(err)
	}

	if file.SchoolID != school.ID {
		t.Fatalf("school = %d, want %d", file.SchoolID, school.ID)
	}
	if file.OriginalName != "Invoice.PDF" || file.MimeType != "application/pdf" {
		t.Fatalf("file = %+v, want the original name and a lowercased MIME", file)
	}
	if !strings.HasPrefix(file.Path, fmt.Sprintf("schools/%d/files/", school.ID)) {
		t.Fatalf("path = %q, want the school namespace", file.Path)
	}
	if !strings.HasSuffix(file.Path, ".pdf") {
		t.Fatalf("path = %q, want the original extension", file.Path)
	}
	if file.SizeBytes != int64(len(content)) {
		t.Fatalf("size = %d, want %d", file.SizeBytes, len(content))
	}
	if want := fmt.Sprintf("%x", sha256.Sum256(content)); file.Checksum != want {
		t.Fatalf("checksum = %q, want %q", file.Checksum, want)
	}
	if file.Disk == "" {
		t.Fatal("disk is empty")
	}
	if file.Category == nil || *file.Category != "invoice" {
		t.Fatalf("category = %v, want invoice", file.Category)
	}

	client.Disk("local").AssertExists(file.Path)
	client.Disk("local").AssertContents(file.Path, string(content))
}

func TestFileContent(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	content := []byte("konten dokumen")

	file, err := documents.StoreFile(ctx, documents.FileInput{OriginalName: "surat.txt", MimeType: "text/plain", Content: content})
	if err != nil {
		t.Fatal(err)
	}

	got, err := documents.FileContent(ctx, file.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("content = %q, want %q", got, content)
	}

	schoolB := client.Create(platformfactories.School)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	if _, err := documents.FileContent(ctxB, file.ID); !isStatus(err, 404) {
		t.Fatalf("cross-school read error = %v, want 404", err)
	}
}

func TestDeleteFile(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	file, err := documents.StoreFile(ctx, documents.FileInput{OriginalName: "hapus.txt", MimeType: "text/plain", Content: []byte("hapus")})
	if err != nil {
		t.Fatal(err)
	}

	if err := documents.DeleteFile(ctx, file.ID); err != nil {
		t.Fatal(err)
	}

	client.Disk("local").AssertMissing(file.Path)
	if _, err := documents.File(ctx, file.ID); !isStatus(err, 404) {
		t.Fatalf("metadata still exists: %v", err)
	}
}

func TestStoreFileValidates(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := documents.FileInput{OriginalName: "a.txt", MimeType: "text/plain", Content: []byte("x")}
	cases := map[string]func(*documents.FileInput){
		"empty name":       func(in *documents.FileInput) { in.OriginalName = " " },
		"long name":        func(in *documents.FileInput) { in.OriginalName = strings.Repeat("a", 256) },
		"invalid mime":     func(in *documents.FileInput) { in.MimeType = "pdf" },
		"invalid category": func(in *documents.FileInput) { in.Category = "Invoice" },
		"empty content":    func(in *documents.FileInput) { in.Content = nil },
		"too large":        func(in *documents.FileInput) { in.Content = make([]byte, documents.MaxFileSize+1) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := documents.StoreFile(ctx, in); !isStatus(err, 422) {
				t.Fatalf("StoreFile() error = %v, want 422", err)
			}
		})
	}
}

func TestFilesUseDistinctSchoolNamespaces(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)

	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	fileA, err := documents.StoreFile(ctxA, documents.FileInput{OriginalName: "a.txt", MimeType: "text/plain", Content: []byte("a")})
	if err != nil {
		t.Fatal(err)
	}
	fileB, err := documents.StoreFile(ctxB, documents.FileInput{OriginalName: "a.txt", MimeType: "text/plain", Content: []byte("b")})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(fileA.Path, fmt.Sprintf("schools/%d/", schoolA.ID)) ||
		!strings.HasPrefix(fileB.Path, fmt.Sprintf("schools/%d/", schoolB.ID)) {
		t.Fatalf("paths = %q and %q, want distinct school namespaces", fileA.Path, fileB.Path)
	}
}

func TestViewFilePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, documents.PermissionFilesView)

	if allowed, err := auth.Can(ctx, policies.ViewFile(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewFile(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageFilePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, documents.PermissionFilesManage)

	if allowed, err := auth.Can(ctx, policies.ManageFile(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func permissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
