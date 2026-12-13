package documents_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/documents"
	documentsmodels "app/modules/documents/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateTemplate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{
		Key:  "report_card",
		Name: "Rapor",
		Body: "<h1>Rapor {{ .student.name }}</h1>",
	})
	if err != nil {
		t.Fatal(err)
	}

	if row.Version != 1 || !row.IsActive || row.Type != "custom" {
		t.Fatalf("template = %+v, want version 1, active, type custom", row)
	}
}

func TestCreateTemplateValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>{{ .name }}</p>"}
	cases := map[string]func(*documents.TemplateInput){
		"invalid key":      func(in *documents.TemplateInput) { in.Key = "Report-Card" },
		"empty name":       func(in *documents.TemplateInput) { in.Name = " " },
		"invalid type":     func(in *documents.TemplateInput) { in.Type = "Rapor Cetak" },
		"empty body":       func(in *documents.TemplateInput) { in.Body = "" },
		"invalid template": func(in *documents.TemplateInput) { in.Body = "{{ .name" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := documents.CreateTemplate(ctx, in); err == nil {
				t.Fatal("CreateTemplate() accepted invalid input")
			}
		})
	}
}

func TestDuplicateTemplateKey(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>{{ .name }}</p>"}
	if _, err := documents.CreateTemplate(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := documents.CreateTemplate(ctx, in); err == nil {
		t.Fatal("CreateTemplate() accepted a duplicate key")
	}
}

func TestUpdateTemplateBumpsVersion(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>{{ .name }}</p>"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := documents.UpdateTemplate(ctx, row.ID, documents.TemplateInput{Name: "Rapor Baru", Body: "<p>Halo {{ .name }}</p>"}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[documentsmodels.DocumentTemplate]().WhereEq("id", row.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Version != 2 || stored.Name != "Rapor Baru" {
		t.Fatalf("template = %+v, want version 2 with the new name", stored)
	}
}

func TestTemplatesAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := documents.CreateTemplate(ctxA, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>x</p>"}); err != nil {
		t.Fatal(err)
	}

	rows, err := documents.Templates(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("templates = %+v, want none for school B", rows)
	}
}

func TestRenderDocument(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>Halo {{ .name }}</p>"})
	if err != nil {
		t.Fatal(err)
	}

	document, err := documents.RenderDocument(ctx, documents.RenderInput{
		TemplateID: row.ID,
		Data:       map[string]any{"name": "Budi"},
		EntityType: "student",
		EntityID:   "S-1",
		CreatedBy:  &user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(document.RenderedHTML, "Halo Budi") {
		t.Fatalf("html = %q, want the rendered name", document.RenderedHTML)
	}
	if document.TemplateKey != "report_card" || document.TemplateVersion != 1 {
		t.Fatalf("document = %+v, want the template snapshot", document)
	}
	if document.EntityType == nil || *document.EntityType != "student" {
		t.Fatalf("entity type = %v, want student", document.EntityType)
	}
	if document.CreatedBy == nil || *document.CreatedBy != user.ID {
		t.Fatalf("created by = %v, want %d", document.CreatedBy, user.ID)
	}
	if document.Data.V["name"] != "Budi" {
		t.Fatalf("data = %+v, want the input snapshot", document.Data.V)
	}
}

func TestRenderEscapesData(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>{{ .name }}</p>"})
	if err != nil {
		t.Fatal(err)
	}

	document, err := documents.RenderDocument(ctx, documents.RenderInput{
		TemplateID: row.ID,
		Data:       map[string]any{"name": "<script>alert(1)</script>"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(document.RenderedHTML, "<script>") {
		t.Fatalf("html = %q, want the script escaped", document.RenderedHTML)
	}
	if !strings.Contains(document.RenderedHTML, "&lt;script&gt;") {
		t.Fatalf("html = %q, want the escaped value", document.RenderedHTML)
	}
}

func TestRenderMissingKey(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>{{ .missing }}</p>"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := documents.RenderDocument(ctx, documents.RenderInput{TemplateID: row.ID}); err == nil {
		t.Fatal("RenderDocument() rendered a missing key")
	}
}

func TestRenderInactiveTemplate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>x</p>"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[documentsmodels.DocumentTemplate]().WhereEq("id", row.ID).Update(ctx, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}

	if _, err := documents.RenderDocument(ctx, documents.RenderInput{TemplateID: row.ID}); err == nil {
		t.Fatal("RenderDocument() accepted an inactive template")
	}
}

func TestRenderCrossSchoolTemplate(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	row, err := documents.CreateTemplate(ctxA, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>x</p>"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := documents.RenderDocument(ctxB, documents.RenderInput{TemplateID: row.ID}); err == nil {
		t.Fatal("RenderDocument() accepted another school's template")
	}
}

func TestGeneratedSnapshotSurvivesTemplateChange(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>Versi satu</p>"})
	if err != nil {
		t.Fatal(err)
	}
	document, err := documents.RenderDocument(ctx, documents.RenderInput{TemplateID: row.ID})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := documents.UpdateTemplate(ctx, row.ID, documents.TemplateInput{Name: "Rapor", Body: "<p>Versi dua</p>"}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[documentsmodels.GeneratedDocument]().WhereEq("id", document.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored.RenderedHTML, "Versi satu") || stored.TemplateVersion != 1 {
		t.Fatalf("document = %+v, want the original render and version", stored)
	}
}

func TestGeneratedDocumentsAreEntityScoped(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := documents.CreateTemplate(ctx, documents.TemplateInput{Key: "report_card", Name: "Rapor", Body: "<p>x</p>"})
	if err != nil {
		t.Fatal(err)
	}

	for _, entity := range []string{"S-1", "S-2"} {
		if _, err := documents.RenderDocument(ctx, documents.RenderInput{TemplateID: row.ID, EntityType: "student", EntityID: entity}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := documents.GeneratedDocuments(ctx, "student", "S-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].EntityID == nil || *rows[0].EntityID != "S-1" {
		t.Fatalf("rows = %+v, want only S-1", rows)
	}
}

func TestManageTemplatesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, documents.PermissionTemplatesManage)

	if allowed, err := auth.Can(ctx, policies.ManageTemplates(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageTemplates(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
