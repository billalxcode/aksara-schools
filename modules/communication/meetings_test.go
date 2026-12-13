package communication_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"

	corefactories "app/database/factories"
	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateMeetingSlot(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := eventTeacher(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	slot, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{
		TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(time.Hour), Location: "  Ruang Guru  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if slot.Status != communicationmodels.MeetingAvailable || slot.Location == nil || *slot.Location != "Ruang Guru" {
		t.Fatalf("slot = %+v, want an available slot with the trimmed location", slot)
	}

	rows, err := communication.MeetingSlots(ctx, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("slots = %d, want 1", len(rows))
	}
}

func TestSlotValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := eventTeacher(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	cases := map[string]communication.MeetingSlotInput{
		"zero start":    {TeacherID: teacher.ID, EndsAt: start},
		"inverted":      {TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(-time.Hour)},
		"long location": {TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(time.Hour), Location: strings.Repeat("a", 256)},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := communication.CreateMeetingSlot(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestSlotRejectsOverlap(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := eventTeacher(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	if _, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{TeacherID: teacher.ID, StartsAt: start.Add(30 * time.Minute), EndsAt: start.Add(90 * time.Minute)}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSlotRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := eventTeacher(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	if _, err := people.SetTeacherStatus(ctx, teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	if _, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(time.Hour)}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSlotTeacherIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	teacherA := eventTeacher(t, ctxA)
	start := time.Now().UTC().Add(time.Hour)

	if _, err := communication.CreateMeetingSlot(ctxB, communication.MeetingSlotInput{TeacherID: teacherA.ID, StartsAt: start, EndsAt: start.Add(time.Hour)}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestBookMeeting(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	slot := meetingSlotIn(t, ctx)
	student := eventStudent(t, ctx)
	parent := client.Create(corefactories.User)

	booked, err := communication.BookMeeting(ctx, slot.ID, communication.MeetingBookingInput{
		StudentID: student.ID, BookedBy: &parent.ID, Agenda: "  Diskusi nilai  ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if booked.Status != communicationmodels.MeetingBooked || booked.BookedAt == nil {
		t.Fatalf("meeting = %+v, want booked with a time", booked)
	}
	if booked.StudentID == nil || *booked.StudentID != student.ID {
		t.Fatalf("student = %v, want %d", booked.StudentID, student.ID)
	}
	if booked.Agenda == nil || *booked.Agenda != "Diskusi nilai" {
		t.Fatalf("agenda = %v, want it trimmed", booked.Agenda)
	}
}

func TestBookUnavailableSlot(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	slot := meetingSlotIn(t, ctx)
	student := eventStudent(t, ctx)

	if _, err := communication.BookMeeting(ctx, slot.ID, communication.MeetingBookingInput{StudentID: student.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := communication.BookMeeting(ctx, slot.ID, communication.MeetingBookingInput{StudentID: student.ID}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestBookStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	slotA := meetingSlotIn(t, ctxA)
	studentB := eventStudent(t, ctxB)

	if _, err := communication.BookMeeting(ctxB, slotA.ID, communication.MeetingBookingInput{StudentID: studentB.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCancelMeeting(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	slot := meetingSlotIn(t, ctx)
	student := eventStudent(t, ctx)

	booked, err := communication.BookMeeting(ctx, slot.ID, communication.MeetingBookingInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	cancelled, err := communication.CancelMeeting(ctx, booked.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != communicationmodels.MeetingCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}

	if _, err := communication.CancelMeeting(ctx, booked.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}
}

func TestCompleteMeeting(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	slot := meetingSlotIn(t, ctx)
	student := eventStudent(t, ctx)

	booked, err := communication.BookMeeting(ctx, slot.ID, communication.MeetingBookingInput{StudentID: student.ID})
	if err != nil {
		t.Fatal(err)
	}

	completed, err := communication.CompleteMeeting(ctx, booked.ID, "  Hasil diskusi  ")
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != communicationmodels.MeetingCompleted || completed.CompletedAt == nil {
		t.Fatalf("meeting = %+v, want completed with a time", completed)
	}
	if completed.Notes == nil || *completed.Notes != "Hasil diskusi" {
		t.Fatalf("notes = %v, want the trimmed notes", completed.Notes)
	}

	if _, err := communication.CompleteMeeting(ctx, booked.ID, ""); !isStatus(err, 422) {
		t.Fatalf("second complete error = %v, want 422", err)
	}
}

func TestViewMeetingsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := eventPermissionContext(t, client, school, communication.PermissionMeetingsView)

	if allowed, err := auth.Can(ctx, policies.ViewMeetings(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewMeetings(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageMeetingsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := eventPermissionContext(t, client, school, communication.PermissionMeetingsManage)

	if allowed, err := auth.Can(ctx, policies.ManageMeetings(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func meetingSlotIn(t *testing.T, ctx context.Context) communicationmodels.ParentTeacherMeeting {
	t.Helper()

	teacher := eventTeacher(t, ctx)
	start := time.Now().UTC().Add(time.Hour)
	slot, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{TeacherID: teacher.ID, StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	return *slot
}
