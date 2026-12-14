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

type eventIndexQuery struct {
	Status  string `json:"status"`
	EventID int64  `json:"event_id"`
	Page    int    `json:"page"`
}

// EventForm creates a school event.
type EventForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	Location    string `json:"location"`
	IsPublic    bool   `json:"is_public"`
	Capacity    *int   `json:"capacity"`
}

// Rules validates the event body.
func (f *EventForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Location, rule.Max(255)),
	)
}

// EventRegistrationForm registers exactly one attendee.
type EventRegistrationForm struct {
	StudentID   *int64 `json:"student_id"`
	TeacherID   *int64 `json:"teacher_id"`
	StaffID     *int64 `json:"staff_id"`
	TicketCount int    `json:"ticket_count"`
}

// Rules validates the registration body.
func (f *EventRegistrationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TicketCount, rule.Required, rule.Min(1), rule.Max(10)),
	)
}

// EventsPage renders events and one event's registrations.
func EventsPage(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params eventIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[communicationmodels.SchoolEvent]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.OrderByDesc("starts_at").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	events := make([]inertia.Props, 0, len(rows))
	for _, event := range rows {
		tickets, err := eventTickets(r, event.ID)
		if err != nil {
			return web.Fail(err)
		}
		item := inertia.Props{
			"id": event.ID, "title": event.Title, "status": event.Status,
			"startsAt": event.StartsAt.Format(time.RFC3339), "endsAt": event.EndsAt.Format(time.RFC3339),
			"tickets": tickets,
		}
		if event.Location != nil {
			item["location"] = *event.Location
		}
		if event.Capacity != nil {
			item["capacity"] = *event.Capacity
		}
		events = append(events, item)
	}

	selectedID := params.EventID
	if selectedID == 0 && len(rows) > 0 {
		selectedID = rows[0].ID
	}

	var selected inertia.Props
	registrations := make([]inertia.Props, 0)
	if selectedID != 0 {
		event, err := model.Query[communicationmodels.SchoolEvent]().
			WhereEq("id", selectedID).
			WhereEq("school_id", school.ID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}

		registrationRows, err := model.Query[communicationmodels.EventRegistration]().
			WhereEq("event_id", event.ID).
			With("student", "teacher", "staff").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		tickets := 0
		for _, registration := range registrationRows {
			attendee := ""
			switch {
			case registration.Student != nil:
				attendee = registration.Student.Name
			case registration.Teacher != nil:
				attendee = registration.Teacher.Name
			case registration.Staff != nil:
				attendee = registration.Staff.Name
			}
			if registration.Status == communicationmodels.RegistrationRegistered || registration.Status == communicationmodels.RegistrationAttended {
				tickets += registration.TicketCount
			}
			registrations = append(registrations, inertia.Props{
				"id": registration.ID, "attendee": attendee, "tickets": registration.TicketCount,
				"status": registration.Status, "registeredAt": registration.RegisteredAt.Format(time.RFC3339),
			})
		}

		selected = inertia.Props{
			"id": event.ID, "title": event.Title, "status": event.Status,
			"startsAt": event.StartsAt.Format(time.RFC3339), "endsAt": event.EndsAt.Format(time.RFC3339),
			"tickets": tickets,
		}
		if event.Description != nil {
			selected["description"] = *event.Description
		}
		if event.Location != nil {
			selected["location"] = *event.Location
		}
		if event.Capacity != nil {
			selected["capacity"] = *event.Capacity
		}
	}

	students, err := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID).WhereEq("status", peoplemodels.StudentStatusActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	teachers, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := model.Query[peoplemodels.Staff]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	personOptions := func(rows []inertia.Props) []inertia.Props { return rows }
	studentOptions := make([]inertia.Props, 0, len(students))
	for _, student := range students {
		studentOptions = append(studentOptions, inertia.Props{"id": student.ID, "name": student.Name})
	}
	teacherOptions := make([]inertia.Props, 0, len(teachers))
	for _, teacher := range teachers {
		teacherOptions = append(teacherOptions, inertia.Props{"id": teacher.ID, "name": teacher.Name})
	}
	staffOptions := make([]inertia.Props, 0, len(staff))
	for _, member := range staff {
		staffOptions = append(staffOptions, inertia.Props{"id": member.ID, "name": member.Name})
	}

	draft, err := model.Query[communicationmodels.SchoolEvent]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.EventStatusDraft).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	published, err := model.Query[communicationmodels.SchoolEvent]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.EventStatusPublished).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	cancelled, err := model.Query[communicationmodels.SchoolEvent]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.EventStatusCancelled).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Communication/Events/Index", inertia.Props{
		"events":        events,
		"event":         selected,
		"registrations": personOptions(registrations),
		"students":      studentOptions,
		"teachers":      teacherOptions,
		"staff":         staffOptions,
		"filters":       inertia.Props{"status": params.Status, "eventId": selectedID},
		"pagination":    inertia.Props{"page": page, "perPage": perPage, "total": total, "lastPage": lastPage},
		"stats":         inertia.Props{"draft": draft, "published": published, "cancelled": cancelled},
	})
}

// StoreEvent creates a draft event.
func StoreEvent(r *web.Request) *web.Response {
	form, err := r.Validate[EventForm]()
	if err != nil {
		return web.Fail(err)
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

	if _, err := communication.CreateEvent(r, communication.EventInput{
		Title: form.Title, Description: form.Description, StartsAt: startsAt, EndsAt: endsAt,
		Location: form.Location, IsPublic: form.IsPublic, Capacity: form.Capacity, CreatedBy: currentUserID(r),
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("title", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Event dibuat.")
}

// PublishEvent opens a draft event.
func PublishEvent(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("event"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := communication.PublishEvent(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Event diterbitkan.")
}

// StoreEventRegistration registers one attendee.
func StoreEventRegistration(r *web.Request) *web.Response {
	eventID, err := strconv.ParseInt(r.PathValue("event"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[EventRegistrationForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := communication.RegisterEvent(r, eventID, communication.AttendeeInput{
		StudentID: form.StudentID, TeacherID: form.TeacherID, StaffID: form.StaffID,
	}, form.TicketCount); err != nil {
		if isUnprocessable(err) {
			return fieldError("ticket_count", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Peserta terdaftar.")
}

// CancelEventRegistration cancels a registration.
func CancelEventRegistration(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("registration"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := communication.CancelRegistration(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pendaftaran dibatalkan.")
}

// AttendEventRegistration marks an attendee as attended.
func AttendEventRegistration(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("registration"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := communication.MarkAttended(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Peserta ditandai hadir.")
}

func eventTickets(r *web.Request, eventID int64) (int, error) {
	rows, err := model.Query[communicationmodels.EventRegistration]().
		WhereEq("event_id", eventID).
		WhereIn("status", []communicationmodels.RegistrationStatus{communicationmodels.RegistrationRegistered, communicationmodels.RegistrationAttended}).
		Get(r)
	if err != nil {
		return 0, err
	}

	tickets := 0
	for _, row := range rows {
		tickets += row.TicketCount
	}

	return tickets, nil
}
