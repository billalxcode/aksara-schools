package school

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type meetingIndexQuery struct {
	Status string `json:"status"`
	Page   int    `json:"page"`
}

// MeetingSlotForm creates a teacher's meeting slot.
type MeetingSlotForm struct {
	TeacherID int64  `json:"teacher_id"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	Location  string `json:"location"`
}

// Rules validates the slot body.
func (f *MeetingSlotForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required),
		rule.Field(&f.Location, rule.Max(255)),
	)
}

// MeetingBookingForm books a slot for one student.
type MeetingBookingForm struct {
	StudentID int64  `json:"student_id"`
	Agenda    string `json:"agenda"`
}

// Rules validates the booking body.
func (f *MeetingBookingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Agenda, rule.Max(5000)),
	)
}

// MeetingCompleteForm closes a meeting with notes.
type MeetingCompleteForm struct {
	Notes string `json:"notes"`
}

// Rules validates the completion body.
func (f *MeetingCompleteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

// MeetingsPage renders meeting slots and bookings.
func MeetingsPage(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params meetingIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[communicationmodels.ParentTeacherMeeting]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.With("teacher", "student").OrderBy("starts_at").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	meetings := make([]inertia.Props, 0, len(rows))
	for _, meeting := range rows {
		item := inertia.Props{
			"id":       meeting.ID,
			"startsAt": meeting.StartsAt.Format(time.RFC3339),
			"endsAt":   meeting.EndsAt.Format(time.RFC3339),
			"status":   meeting.Status,
		}
		if meeting.Teacher != nil {
			item["teacher"] = meeting.Teacher.Name
		}
		if meeting.Student != nil {
			item["student"] = meeting.Student.Name
		}
		if meeting.Location != nil {
			item["location"] = *meeting.Location
		}
		if meeting.Agenda != nil {
			item["agenda"] = *meeting.Agenda
		}
		if meeting.Notes != nil {
			item["notes"] = *meeting.Notes
		}
		meetings = append(meetings, item)
	}

	teachers, err := model.Query[peoplemodels.Teacher]().
		WhereEq("school_id", school.ID).
		WhereEq("employment_status", peoplemodels.EmploymentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	teacherOptions := make([]inertia.Props, 0, len(teachers))
	for _, teacher := range teachers {
		teacherOptions = append(teacherOptions, inertia.Props{"id": teacher.ID, "name": teacher.Name})
	}

	students, err := model.Query[peoplemodels.Student]().
		WhereEq("school_id", school.ID).
		WhereEq("status", peoplemodels.StudentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	studentOptions := make([]inertia.Props, 0, len(students))
	for _, student := range students {
		studentOptions = append(studentOptions, inertia.Props{"id": student.ID, "name": student.Name})
	}

	counts := map[communicationmodels.MeetingStatus]int{}
	for _, status := range []communicationmodels.MeetingStatus{
		communicationmodels.MeetingAvailable, communicationmodels.MeetingBooked,
		communicationmodels.MeetingCompleted, communicationmodels.MeetingCancelled,
	} {
		count, err := model.Query[communicationmodels.ParentTeacherMeeting]().WhereEq("school_id", school.ID).WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[status] = count
	}

	return inertia.Render("School/Admin/Communication/Meetings/Index", inertia.Props{
		"meetings": meetings,
		"teachers": teacherOptions,
		"students": studentOptions,
		"filters":  inertia.Props{"status": params.Status},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{
			"available": counts[communicationmodels.MeetingAvailable],
			"booked":    counts[communicationmodels.MeetingBooked],
			"completed": counts[communicationmodels.MeetingCompleted],
			"cancelled": counts[communicationmodels.MeetingCancelled],
		},
	})
}

// StoreMeetingSlot adds an available slot.
func StoreMeetingSlot(r *web.Request) *web.Response {
	form, err := r.Validate[MeetingSlotForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.TeacherID == 0 {
		return fieldError("teacher_id", "Guru wajib dipilih.")
	}

	location, err := platform.Location(r)
	if err != nil {
		return web.Fail(err)
	}
	startsAt, err := time.ParseInLocation("2006-01-02T15:04", form.StartsAt, location)
	if err != nil {
		return fieldError("starts_at", "Waktu mulai tidak valid.")
	}
	endsAt, err := time.ParseInLocation("2006-01-02T15:04", form.EndsAt, location)
	if err != nil {
		return fieldError("ends_at", "Waktu selesai tidak valid.")
	}

	if _, err := communication.CreateMeetingSlot(r, communication.MeetingSlotInput{
		TeacherID: form.TeacherID, StartsAt: startsAt, EndsAt: endsAt, Location: form.Location,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("starts_at", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Slot pertemuan dibuat.")
}

// BookMeeting reserves a slot for a student.
func BookMeeting(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("meeting"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[MeetingBookingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StudentID == 0 {
		return fieldError("student_id", "Siswa wajib dipilih.")
	}

	if _, err := communication.BookMeeting(r, id, communication.MeetingBookingInput{
		StudentID: form.StudentID, BookedBy: currentUserID(r), Agenda: form.Agenda,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("student_id", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pertemuan dipesan.")
}

// CancelMeeting cancels a booked slot.
func CancelMeeting(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("meeting"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := communication.CancelMeeting(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pertemuan dibatalkan.")
}

// CompleteMeeting closes a booked slot with notes.
func CompleteMeeting(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("meeting"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[MeetingCompleteForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := communication.CompleteMeeting(r, id, form.Notes); err != nil {
		if isUnprocessable(err) {
			return fieldError("notes", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pertemuan diselesaikan.")
}
