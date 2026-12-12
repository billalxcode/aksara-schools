package platform_test

import (
	"testing"

	"go.laravel.com/auth"

	corefactories "app/database/factories"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestRecordAudit(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	entry, err := platform.RecordAudit(ctx, platform.AuditEntry{
		Action:        "identity.role.created",
		EntityType:    "role",
		EntityID:      "7",
		Before:        map[string]any{"name": "Lama"},
		After:         map[string]any{"name": "Baru"},
		Reason:        "  permintaan admin  ",
		IPAddress:     "127.0.0.1",
		CorrelationID: "req-1",
		Source:        platform.AuditSourceWeb,
	})
	if err != nil {
		t.Fatal(err)
	}

	if entry.SchoolID == nil || *entry.SchoolID != school.ID {
		t.Fatalf("school = %v, want %d from context", entry.SchoolID, school.ID)
	}
	if entry.Action != "identity.role.created" || entry.Source != "web" {
		t.Fatalf("entry = %+v, want the action and source", entry)
	}
	if entry.Reason == nil || *entry.Reason != "permintaan admin" {
		t.Fatalf("reason = %v, want it trimmed", entry.Reason)
	}
	if entry.CreatedAt.IsZero() {
		t.Fatal("created_at is zero")
	}
	if entry.ChangedFields == nil || len(entry.ChangedFields.V) != 1 || entry.ChangedFields.V[0] != "name" {
		t.Fatalf("changed fields = %+v, want [name]", entry.ChangedFields)
	}
}

func TestRecordAuditWithoutTenant(t *testing.T) {
	client := testkit.New(t)

	entry, err := platform.RecordAudit(client.Context(), platform.AuditEntry{Action: "platform.admin.granted"})
	if err != nil {
		t.Fatal(err)
	}
	if entry.SchoolID != nil {
		t.Fatalf("school = %v, want nil for a platform event", entry.SchoolID)
	}
	if entry.Source != "system" {
		t.Fatalf("source = %q, want the system default", entry.Source)
	}
}

func TestRecordAuditRedactsSensitive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	entry, err := platform.RecordAudit(ctx, platform.AuditEntry{
		Action: "identity.user.updated",
		Before: map[string]any{"password": "lama", "profile": map[string]any{"token": "abc", "city": "Bandung"}},
		After:  map[string]any{"password": "baru", "profile": map[string]any{"token": "xyz", "city": "Jakarta"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	before, ok := entry.Before.V.(map[string]any)
	if !ok {
		t.Fatalf("before = %T, want a map", entry.Before.V)
	}
	if before["password"] != "[REDACTED]" {
		t.Fatalf("password = %v, want it redacted", before["password"])
	}
	profile, ok := before["profile"].(map[string]any)
	if !ok || profile["token"] != "[REDACTED]" || profile["city"] != "Bandung" {
		t.Fatalf("profile = %+v, want the token redacted and city kept", before["profile"])
	}

	changed := entry.ChangedFields.V
	want := map[string]bool{"password": true, "profile": true}
	if len(changed) != len(want) {
		t.Fatalf("changed fields = %v, want password and profile", changed)
	}
	for _, field := range changed {
		if !want[field] {
			t.Fatalf("changed fields = %v, want password and profile", changed)
		}
	}
}

func TestRecordAuditRejectsInvalidAction(t *testing.T) {
	client := testkit.New(t)

	for _, action := range []string{"", "Created", "identity..created", "identity.role.created!"} {
		if _, err := platform.RecordAudit(client.Context(), platform.AuditEntry{Action: action}); !isStatus(err, 422) {
			t.Errorf("RecordAudit(%q) error = %v, want 422", action, err)
		}
	}
}

func TestRecordAuditRejectsInvalidSource(t *testing.T) {
	client := testkit.New(t)

	if _, err := platform.RecordAudit(client.Context(), platform.AuditEntry{Action: "identity.role.created", Source: "email"}); !isStatus(err, 422) {
		t.Fatalf("RecordAudit() error = %v, want 422", err)
	}
}

func TestAuditLogsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.RecordAudit(ctxA, platform.AuditEntry{Action: "identity.role.created"}); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.RecordAudit(ctxB, platform.AuditEntry{Action: "identity.role.created"}); err != nil {
		t.Fatal(err)
	}

	rows, err := platform.AuditLogs(ctxA, platform.AuditFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SchoolID == nil || *rows[0].SchoolID != schoolA.ID {
		t.Fatalf("rows = %+v, want only school A's audit entry", rows)
	}
}

func TestAuditLogsFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	actor := client.Create(corefactories.User)

	for _, entry := range []platform.AuditEntry{
		{Action: "identity.role.created", EntityType: "role", ActorID: &actor.ID},
		{Action: "identity.role.deleted", EntityType: "role"},
		{Action: "platform.school.updated", EntityType: "school"},
	} {
		if _, err := platform.RecordAudit(ctx, entry); err != nil {
			t.Fatal(err)
		}
	}

	cases := []struct {
		filter platform.AuditFilter
		want   int
	}{
		{platform.AuditFilter{}, 3},
		{platform.AuditFilter{Action: "identity.role.created"}, 1},
		{platform.AuditFilter{EntityType: "role"}, 2},
		{platform.AuditFilter{ActorID: &actor.ID}, 1},
		{platform.AuditFilter{Limit: 2}, 2},
		{platform.AuditFilter{Limit: 99999}, 3},
	}

	for _, tc := range cases {
		rows, err := platform.AuditLogs(ctx, tc.filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != tc.want {
			t.Fatalf("AuditLogs(%+v) = %d rows, want %d", tc.filter, len(rows), tc.want)
		}
	}
}

func TestAuditLogsRequiresTenant(t *testing.T) {
	client := testkit.New(t)

	if _, err := platform.AuditLogs(client.Context(), platform.AuditFilter{}); err == nil {
		t.Fatal("AuditLogs() without a tenant returned no error")
	}
}

func TestViewAuditPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionAuditView)

	if allowed, err := auth.Can(ctx, policies.ViewAudit(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewAudit(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
