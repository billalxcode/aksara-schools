package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/modules/communication"
	"app/modules/communication/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestMeetingPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/meetings").
		AssertRedirect("/login")
}

func TestMeetingIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/meetings").
		AssertOK().
		AssertInertia("School/Admin/Communication/Meetings/Index").
		AssertProp("stats.available", 0)
}

func TestMeetingCanBeBookedAndCompleted(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "T-001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}
	student, err := people.CreateStudent(ctx, people.StudentInput{NIS: "M-001", Name: "Siti", Gender: peoplemodels.GenderFemale, DateOfBirth: featureDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/meetings", url.Values{
			"teacher_id": {itoa(teacher.ID)}, "starts_at": {"2026-08-01T09:00"}, "ends_at": {"2026-08-01T10:00"}, "location": {"Ruang Guru"},
		}).
		AssertOK()

	meeting, err := model.Query[models.ParentTeacherMeeting]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if meeting.Status != models.MeetingAvailable {
		t.Fatalf("status = %q, want available", meeting.Status)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/meetings/"+itoa(meeting.ID)+"/book", url.Values{
			"student_id": {itoa(student.ID)}, "agenda": {"Diskusi nilai"},
		}).
		AssertOK()

	booked, err := model.Query[models.ParentTeacherMeeting]().WhereEq("id", meeting.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if booked.Status != models.MeetingBooked || booked.StudentID == nil {
		t.Fatalf("meeting = %+v, want booked with a student", booked)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/meetings/"+itoa(meeting.ID)+"/complete", url.Values{"notes": {"Selesai dibahas"}}).
		AssertOK()

	completed, err := model.Query[models.ParentTeacherMeeting]().WhereEq("id", meeting.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != models.MeetingCompleted || completed.Notes == nil {
		t.Fatalf("meeting = %+v, want completed with notes", completed)
	}
}

func TestMeetingIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "T-001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	meeting, err := communication.CreateMeetingSlot(ctx, communication.MeetingSlotInput{TeacherID: teacher.ID, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/meetings/"+itoa(meeting.ID)+"/cancel", nil).
		AssertForbidden()
}
