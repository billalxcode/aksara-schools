package wellbeing_test

import (
	"testing"
	"time"

	"go.laravel.com/auth"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	platformfactories "app/modules/platform/database/factories"
	"app/modules/wellbeing"
	wellbeingmodels "app/modules/wellbeing/models"
	"app/policies"
	testkit "app/tests"
)

func TestAddHealthNote(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")

	note, err := wellbeing.AddHealthNote(ctx, wellbeing.HealthNoteInput{
		StudentID:   student.ID,
		Category:    wellbeingmodels.HealthNoteAllergy,
		Description: "  Alergi kacang  ",
		RecordedOn:  mustDate(t, "2026-08-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if note.Description != "Alergi kacang" {
		t.Fatalf("description = %q, want it trimmed", note.Description)
	}

	rows, err := wellbeing.HealthNotes(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
}

func TestHealthNoteValidates(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]wellbeing.HealthNoteInput{
		"invalid category": {StudentID: student.ID, Category: "fever", Description: "Demam"},
		"empty":            {StudentID: student.ID, Description: " "},
		"long":             {StudentID: student.ID, Description: string(long)},
		"future date":      {StudentID: student.ID, Description: "Demam", RecordedOn: mustDate(t, "2999-01-01")},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := wellbeing.AddHealthNote(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestHealthNoteIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	_, _, studentA, _ := counselingFixtures(t, client, "7")
	_, ctxB, _, _ := counselingFixtures(t, client, "8")

	_, err := wellbeing.AddHealthNote(ctxB, wellbeing.HealthNoteInput{StudentID: studentA.ID, Description: "Alergi"})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestRecordHealthVisit(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")

	visit, err := wellbeing.RecordHealthVisit(ctx, wellbeing.HealthVisitInput{
		StudentID: student.ID,
		VisitedAt: time.Now().UTC().Add(-time.Hour),
		Complaint: "  Pusing  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if visit.Complaint != "Pusing" || visit.Status != wellbeingmodels.HealthVisitOpen {
		t.Fatalf("visit = %+v, want an open visit with trimmed complaint", visit)
	}
}

func TestHealthVisitValidates(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")
	long := make([]byte, 2001)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]wellbeing.HealthVisitInput{
		"empty complaint": {StudentID: student.ID, VisitedAt: time.Now().UTC()},
		"future visit":    {StudentID: student.ID, VisitedAt: time.Now().UTC().Add(24 * time.Hour), Complaint: "Pusing"},
		"long complaint":  {StudentID: student.ID, VisitedAt: time.Now().UTC(), Complaint: string(long)},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := wellbeing.RecordHealthVisit(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestResolveHealthVisit(t *testing.T) {
	client := testkit.New(t)
	_, ctx, student, _ := counselingFixtures(t, client, "7")

	visit, err := wellbeing.RecordHealthVisit(ctx, wellbeing.HealthVisitInput{StudentID: student.ID, VisitedAt: time.Now().UTC().Add(-time.Hour), Complaint: "Pusing"})
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := wellbeing.ResolveHealthVisit(ctx, visit.ID, wellbeingmodels.HealthVisitTreated, "  Diberi obat  ")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != wellbeingmodels.HealthVisitTreated || resolved.ResolvedAt == nil {
		t.Fatalf("visit = %+v, want treated with a time", resolved)
	}
	if resolved.Action == nil || *resolved.Action != "Diberi obat" {
		t.Fatalf("action = %v, want the trimmed action", resolved.Action)
	}

	if _, err := wellbeing.ResolveHealthVisit(ctx, visit.ID, wellbeingmodels.HealthVisitClosed, ""); !isStatus(err, 422) {
		t.Fatalf("second resolve error = %v, want 422", err)
	}

	second, err := wellbeing.RecordHealthVisit(ctx, wellbeing.HealthVisitInput{StudentID: student.ID, VisitedAt: time.Now().UTC().Add(-time.Hour), Complaint: "Mual"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wellbeing.ResolveHealthVisit(ctx, second.ID, wellbeingmodels.HealthVisitOpen, ""); !isStatus(err, 422) {
		t.Fatalf("open status error = %v, want 422", err)
	}
}

func TestHealthVisitsFilterStudent(t *testing.T) {
	client := testkit.New(t)
	_, ctx, first, _ := counselingFixtures(t, client, "7")

	second, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "2026777", Name: "Siswa Lain", Gender: peoplemodels.GenderFemale, DateOfBirth: mustDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, studentID := range []int64{first.ID, second.ID} {
		if _, err := wellbeing.RecordHealthVisit(ctx, wellbeing.HealthVisitInput{StudentID: studentID, VisitedAt: time.Now().UTC().Add(-time.Hour), Complaint: "Pusing"}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := wellbeing.HealthVisits(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID != first.ID {
		t.Fatalf("rows = %+v, want only the first student", rows)
	}
}

func TestHealthVisitIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	_, ctxA, studentA, _ := counselingFixtures(t, client, "7")
	_, ctxB, _, _ := counselingFixtures(t, client, "8")

	visit, err := wellbeing.RecordHealthVisit(ctxA, wellbeing.HealthVisitInput{StudentID: studentA.ID, VisitedAt: time.Now().UTC().Add(-time.Hour), Complaint: "Pusing"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := wellbeing.ResolveHealthVisit(ctxB, visit.ID, wellbeingmodels.HealthVisitTreated, ""); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewHealthPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, wellbeing.PermissionHealthView)

	if allowed, err := auth.Can(ctx, policies.ViewStudentHealth(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewStudentHealth(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageHealthPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, wellbeing.PermissionHealthManage)

	if allowed, err := auth.Can(ctx, policies.ManageStudentHealth(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}
