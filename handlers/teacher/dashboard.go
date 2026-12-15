package teacher

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	academicsmodels "app/modules/academics/models"
	communicationmodels "app/modules/communication/models"
	learningmodels "app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

var weekdayNames = [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// Dashboard renders the teacher's day: schedule, classes, missing attendance,
// and pending grading.
func Dashboard(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	teacher, err := model.Query[peoplemodels.Teacher]().
		WhereEq("school_id", school.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return platform.AbortRequest(r, http.StatusForbidden, "forbidden", "Akun belum terhubung ke data guru.")
		}

		return web.Fail(err)
	}

	now := time.Now()
	day := int(now.Weekday())
	if day == 0 {
		day = 7
	}

	todaySchedule, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", school.ID).
		WhereEq("teacher_id", teacher.ID).
		WhereEq("day_of_week", day).
		With("class", "subject", "period").
		OrderBy("period_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	allSchedules, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", school.ID).
		WhereEq("teacher_id", teacher.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classIDs := make([]int64, 0)
	seen := map[int64]bool{}
	for _, entry := range allSchedules {
		if !seen[entry.ClassID] {
			seen[entry.ClassID] = true
			classIDs = append(classIDs, entry.ClassID)
		}
	}

	classes := make([]inertia.Props, 0, len(classIDs))
	studentCount := 0
	if len(classIDs) > 0 {
		classRows, err := model.Query[academicsmodels.Class]().WhereIn("id", classIDs).OrderBy("display_name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, class := range classRows {
			count, err := model.Query[peoplemodels.Student]().
				WhereEq("class_id", class.ID).
				WhereEq("status", peoplemodels.StudentStatusActive).
				Count(r)
			if err != nil {
				return web.Fail(err)
			}
			studentCount += count
			classes = append(classes, inertia.Props{"id": class.ID, "name": class.DisplayName, "students": count})
		}
	}

	missingAttendance := 0
	schedule := make([]inertia.Props, 0, len(todaySchedule))
	for _, entry := range todaySchedule {
		recorded, err := model.Query[schedmodels.AttendanceRecord]().
			WhereEq("class_id", entry.ClassID).
			WhereEq("period_id", entry.PeriodID).
			WhereEq("date", date.Of(now)).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !recorded {
			missingAttendance++
		}

		item := inertia.Props{"id": entry.ID, "classId": entry.ClassID}
		if entry.Class != nil {
			item["class"] = entry.Class.DisplayName
		}
		if entry.Subject != nil {
			item["subject"] = entry.Subject.Name
		}
		if entry.Period != nil {
			item["period"] = entry.Period.Name
			item["startsAtMinute"] = entry.Period.StartsAtMinute
			item["endsAtMinute"] = entry.Period.EndsAtMinute
		}
		schedule = append(schedule, item)
	}

	assignments, err := model.Query[learningmodels.Assignment]().
		WhereEq("school_id", school.ID).
		WhereEq("teacher_id", teacher.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	pendingGrading := 0
	if len(assignments) > 0 {
		assignmentIDs := make([]int64, len(assignments))
		for i, assignment := range assignments {
			assignmentIDs[i] = assignment.ID
		}
		pendingGrading, err = model.Query[learningmodels.AssignmentSubmission]().
			WhereIn("assignment_id", assignmentIDs).
			WhereIn("status", []learningmodels.SubmissionStatus{learningmodels.SubmissionStatusSubmitted, learningmodels.SubmissionStatusLate}).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	announcementRows, err := model.Query[communicationmodels.Announcement]().
		WhereEq("school_id", school.ID).
		WhereEq("status", communicationmodels.AnnouncementStatusPublished).
		OrderByDesc("published_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	announcements := make([]inertia.Props, 0, len(announcementRows))
	for _, announcement := range announcementRows {
		item := inertia.Props{"id": announcement.ID, "title": announcement.Title}
		if announcement.PublishedAt != nil {
			item["publishedAt"] = announcement.PublishedAt.Format(time.RFC3339)
		}
		announcements = append(announcements, item)
	}

	substituteRows, err := model.Query[schedmodels.SubstituteAssignment]().
		WhereEq("school_id", school.ID).
		WhereEq("substitute_teacher_id", teacher.ID).
		WhereEq("status", schedmodels.SubstituteStatusAssigned).
		OrderBy("date").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	substitutes := make([]inertia.Props, 0, len(substituteRows))
	for _, substitute := range substituteRows {
		substitutes = append(substitutes, inertia.Props{
			"id": substitute.ID, "date": substitute.Date.String(), "scheduleId": substitute.ScheduleID,
		})
	}

	return inertia.Render("Teacher/Dashboard", inertia.Props{
		"teacher": inertia.Props{"name": teacher.Name, "employeeNumber": teacher.EmployeeNumber},
		"today": inertia.Props{
			"label":     fmt.Sprintf("%s, %d %s %d", weekdayNames[day-1], now.Day(), monthNames[now.Month()-1], now.Year()),
			"dayOfWeek": day,
		},
		"stats": inertia.Props{
			"slots":          len(todaySchedule),
			"classes":        len(classIDs),
			"students":       studentCount,
			"pendingGrading": pendingGrading,
		},
		"schedule":      schedule,
		"classes":       classes,
		"attendance":    inertia.Props{"missing": missingAttendance, "recorded": len(todaySchedule) - missingAttendance},
		"announcements": announcements,
		"substitutes":   substitutes,
	})
}
