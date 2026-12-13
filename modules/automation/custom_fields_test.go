package automation_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/identity"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateFieldDefinition(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	definition, err := automation.CreateFieldDefinition(ctx, automation.FieldDefinitionInput{
		EntityType: "student",
		Key:        "blood_type",
		Label:      "Golongan Darah",
		FieldType:  automationmodels.CustomFieldSelect,
		Options:    []string{"A", "B", "AB", "O"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if definition.SchoolID != school.ID {
		t.Fatalf("school = %d, want %d", definition.SchoolID, school.ID)
	}
	if definition.Options == nil || len(definition.Options.V) != 4 {
		t.Fatalf("options = %+v, want four stored options", definition.Options)
	}
}

func TestCreateFieldDefinitionValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := automation.FieldDefinitionInput{EntityType: "student", Key: "nickname", Label: "Panggilan", FieldType: automationmodels.CustomFieldText}
	cases := map[string]func(*automation.FieldDefinitionInput){
		"invalid entity": func(in *automation.FieldDefinitionInput) { in.EntityType = "Student" },
		"invalid key":    func(in *automation.FieldDefinitionInput) { in.Key = "Nick-Name" },
		"empty label":    func(in *automation.FieldDefinitionInput) { in.Label = " " },
		"invalid type":   func(in *automation.FieldDefinitionInput) { in.FieldType = "file" },
		"select no options": func(in *automation.FieldDefinitionInput) {
			in.FieldType = automationmodels.CustomFieldSelect
		},
		"text with options": func(in *automation.FieldDefinitionInput) { in.Options = []string{"A"} },
		"select duplicate option": func(in *automation.FieldDefinitionInput) {
			in.FieldType = automationmodels.CustomFieldSelect
			in.Options = []string{"A", "A"}
		},
		"select empty option": func(in *automation.FieldDefinitionInput) {
			in.FieldType = automationmodels.CustomFieldSelect
			in.Options = []string{""}
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := automation.CreateFieldDefinition(ctx, in); err == nil {
				t.Fatal("CreateFieldDefinition() accepted invalid input")
			}
		})
	}
}

func TestDefinitionIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := automation.CreateFieldDefinition(ctxA, automation.FieldDefinitionInput{
		EntityType: "student", Key: "nickname", Label: "Panggilan", FieldType: automationmodels.CustomFieldText,
	}); err != nil {
		t.Fatal(err)
	}

	definitions, err := automation.FieldDefinitions(ctxB, "student")
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 0 {
		t.Fatalf("definitions = %+v, want none for school B", definitions)
	}
}

func TestDuplicateKeyRejected(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := automation.FieldDefinitionInput{EntityType: "student", Key: "nickname", Label: "Panggilan", FieldType: automationmodels.CustomFieldText}
	if _, err := automation.CreateFieldDefinition(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.CreateFieldDefinition(ctx, in); !isErrorStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestSetAndReadValues(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	text := fieldDefinition(t, ctx, "student", "nickname", automationmodels.CustomFieldText, nil)
	number := fieldDefinition(t, ctx, "student", "height", automationmodels.CustomFieldNumber, nil)
	flag := fieldDefinition(t, ctx, "student", "active", automationmodels.CustomFieldBoolean, nil)
	birth := fieldDefinition(t, ctx, "student", "birth_date", automationmodels.CustomFieldDate, nil)
	blood := fieldDefinition(t, ctx, "student", "blood_type", automationmodels.CustomFieldSelect, []string{"A", "B"})
	subjects := fieldDefinition(t, ctx, "student", "subjects", automationmodels.CustomFieldMultiSelect, []string{"Math", "Science"})

	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	values := []struct {
		definition int64
		value      any
	}{
		{text.ID, "Budi"},
		{number.ID, numeric.MustParse("165.5")},
		{flag.ID, true},
		{birth.ID, date},
		{blood.ID, "A"},
		{subjects.ID, []string{"Math", "Science"}},
	}
	for _, item := range values {
		if _, err := automation.SetFieldValue(ctx, item.definition, "S-1", item.value); err != nil {
			t.Fatal(err)
		}
	}

	got := valuesByKey(t, ctx, "S-1")
	if got["nickname"] != "Budi" {
		t.Fatalf("nickname = %v, want Budi", got["nickname"])
	}
	if amount, ok := got["height"].(numeric.Decimal); !ok || !amount.Equal(numeric.MustParse("165.5")) {
		t.Fatalf("height = %v, want 165.5", got["height"])
	}
	if active, ok := got["active"].(bool); !ok || !active {
		t.Fatalf("active = %v, want true", got["active"])
	}
	if when, ok := got["birth_date"].(time.Time); !ok || !when.Equal(date) {
		t.Fatalf("birth_date = %v, want %s", got["birth_date"], date)
	}
	if got["blood_type"] != "A" {
		t.Fatalf("blood_type = %v, want A", got["blood_type"])
	}
	if subjects, ok := got["subjects"].([]any); !ok || len(subjects) != 2 {
		t.Fatalf("subjects = %v, want two selected options", got["subjects"])
	}
}

func TestSelectValueMustBeOption(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	blood := fieldDefinition(t, ctx, "student", "blood_type", automationmodels.CustomFieldSelect, []string{"A", "B"})

	if _, err := automation.SetFieldValue(ctx, blood.ID, "S-1", "C"); err == nil {
		t.Fatal("SetFieldValue() accepted an option outside the list")
	}
}

func TestMultiSelectValueMustBeOptions(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	subjects := fieldDefinition(t, ctx, "student", "subjects", automationmodels.CustomFieldMultiSelect, []string{"Math", "Science"})

	if _, err := automation.SetFieldValue(ctx, subjects.ID, "S-1", []string{"Math", "Art"}); err == nil {
		t.Fatal("SetFieldValue() accepted an option outside the list")
	}
}

func TestSetValueUpserts(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	nickname := fieldDefinition(t, ctx, "student", "nickname", automationmodels.CustomFieldText, nil)
	if _, err := automation.SetFieldValue(ctx, nickname.ID, "S-1", "Lama"); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.SetFieldValue(ctx, nickname.ID, "S-1", "Baru"); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[automationmodels.CustomFieldValue]().WhereEq("definition_id", nickname.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}
	if got := valuesByKey(t, ctx, "S-1")["nickname"]; got != "Baru" {
		t.Fatalf("nickname = %v, want Baru", got)
	}
}

func TestSetValueIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	nickname := fieldDefinition(t, ctxA, "student", "nickname", automationmodels.CustomFieldText, nil)

	if _, err := automation.SetFieldValue(ctxB, nickname.ID, "S-1", "Curang"); !isErrorStatus(err, 404) {
		t.Fatalf("cross-school set error = %v, want 404", err)
	}
}

func TestDeleteFieldValue(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	nickname := fieldDefinition(t, ctx, "student", "nickname", automationmodels.CustomFieldText, nil)
	if _, err := automation.SetFieldValue(ctx, nickname.ID, "S-1", "Budi"); err != nil {
		t.Fatal(err)
	}

	if err := automation.DeleteFieldValue(ctx, nickname.ID, "S-1"); err != nil {
		t.Fatal(err)
	}
	if got := valuesByKey(t, ctx, "S-1")["nickname"]; got != nil {
		t.Fatalf("nickname = %v, want nil after delete", got)
	}
	if err := automation.DeleteFieldValue(ctx, nickname.ID, "S-1"); err != nil {
		t.Fatalf("second delete = %v, want a no-op", err)
	}
}

func TestManageCustomFieldsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)

	membership := schoolMember(t, client, school)
	grantPermission(t, client, school, &membership, automation.PermissionCustomFieldsManage)
	user := userOf(t, client, membership.UserID)
	ctx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)

	if allowed, err := auth.Can(ctx, policies.ManageCustomFields(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageCustomFields(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}

	plain := schoolMember(t, client, school)
	plainUser := userOf(t, client, plain.UserID)
	plainCtx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &plain), &plainUser)
	if allowed, err := auth.Can(plainCtx, policies.ManageCustomFields(&school)); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}

func fieldDefinition(t *testing.T, ctx context.Context, entityType, key string, fieldType automationmodels.CustomFieldType, options []string) automationmodels.CustomFieldDefinition {
	t.Helper()

	definition, err := automation.CreateFieldDefinition(ctx, automation.FieldDefinitionInput{
		EntityType: entityType,
		Key:        key,
		Label:      key,
		FieldType:  fieldType,
		Options:    options,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *definition
}

func valuesByKey(t *testing.T, ctx context.Context, entityID string) map[string]any {
	t.Helper()

	values, err := automation.FieldValues(ctx, "student", entityID)
	if err != nil {
		t.Fatal(err)
	}

	byKey := make(map[string]any, len(values))
	for _, item := range values {
		byKey[item.Definition.Key] = item.Value
	}

	return byKey
}
