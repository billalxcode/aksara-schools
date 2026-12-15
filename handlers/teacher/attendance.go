package teacher

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
)

type attendanceIndexQuery struct {
	ClassID  int64  `json:"class_id"`
	PeriodID int64  `json:"period_id"`
	Date     string `json:"date"`
}

// AttendanceForm saves a checklist.
type AttendanceForm struct {
	ClassID  int64             `json:"class_id"`
	PeriodID *int64            `json:"period_id"`
	Date     string            `json:"date"`
	Note     string            `json:"note"`
	Statuses map[string]string `json:"statuses"`
}

// Rules validates the save body.
func (f *AttendanceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

var attendanceStatuses = []schedmodels.AttendanceStatus{
	schedmodels.AttendancePresent, schedmodels.AttendanceLate, schedmodels.AttendancePermission,
	schedmodels.AttendanceSick, schedmodels.AttendanceAbsent, schedmodels.AttendanceExcused,
}

// AttendancePage renders the checklist for one class and date.
func AttendancePage(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	var params attendanceIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", schoolID).
		WhereEq("teacher_id", teacher.ID).
		With("class").
		OrderBy("day_of_week").
		OrderBy("period_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classIDs := make([]int64, 0)
	seen := map[int64]bool{}
	for _, entry := range schedules {
		if !seen[entry.ClassID] {
			seen[entry.ClassID] = true
			classIDs = append(classIDs, entry.ClassID)
		}
	}
	classRows := make([]inertia.Props, 0)
	if len(classIDs) > 0 {
		classes, err := model.Query[academicsmodels.Class]().WhereIn("id", classIDs).OrderBy("display_name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, class := range classes {
			classRows = append(classRows, inertia.Props{"id": class.ID, "name": class.DisplayName})
		}
	}

	selectedClass := params.ClassID
	if selectedClass == 0 && len(classIDs) > 0 {
		selectedClass = classIDs[0]
	}
	if !seen[selectedClass] {
		selectedClass = 0
	}

	on := date.Of(time.Now())
	if params.Date != "" {
		if parsed, err := date.Parse(params.Date); err == nil {
			on = parsed
		}
	}

	periods, err := model.Query[schedmodels.TimetablePeriod]().WhereEq("school_id", schoolID).OrderBy("sequence").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	periodOptions := make([]inertia.Props, 0, len(periods))
	for _, period := range periods {
		periodOptions = append(periodOptions, inertia.Props{"id": period.ID, "name": period.Name})
	}

	students := make([]inertia.Props, 0)
	summary := map[schedmodels.AttendanceStatus]int{}
	if selectedClass != 0 {
		roster, err := model.Query[peoplemodels.Student]().
			WhereEq("class_id", selectedClass).
			WhereEq("status", peoplemodels.StudentStatusActive).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		query := model.Query[schedmodels.AttendanceRecord]().
			WhereEq("class_id", selectedClass).
			WhereEq("date", on)
		if params.PeriodID != 0 {
			query = query.WhereEq("period_id", params.PeriodID)
		} else {
			query = query.WhereNull("period_id")
		}
		records, err := query.Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byStudent := map[int64]schedmodels.AttendanceRecord{}
		for _, record := range records {
			byStudent[record.StudentID] = record
			summary[record.Status]++
		}

		for _, student := range roster {
			item := inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS}
			if record, ok := byStudent[student.ID]; ok {
				item["status"] = record.Status
			}
			students = append(students, item)
		}
	}

	summaryProps := inertia.Props{}
	for _, status := range attendanceStatuses {
		summaryProps[string(status)] = summary[status]
	}

	return inertia.Render("Teacher/Attendance/Index", inertia.Props{
		"classes":  classRows,
		"periods":  periodOptions,
		"students": students,
		"summary":  summaryProps,
		"statuses": attendanceStatuses,
		"filters":  inertia.Props{"classId": selectedClass, "periodId": params.PeriodID, "date": on.String()},
	})
}

// SaveAttendance stores the checklist in one transaction.
func SaveAttendance(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[AttendanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ClassID == 0 {
		return fieldErrorLocal("class_id", "Kelas wajib dipilih.")
	}

	on, err := date.Parse(form.Date)
	if err != nil {
		return fieldErrorLocal("date", "Tanggal tidak valid.")
	}

	teaches, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", schoolID).
		WhereEq("teacher_id", teacher.ID).
		WhereEq("class_id", form.ClassID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !teaches {
		return fieldErrorLocal("class_id", "Anda tidak mengajar kelas ini.")
	}

	var recordedBy *int64
	if user := models.CurrentUser(r); user != nil {
		recordedBy = &user.ID
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for key, raw := range form.Statuses {
			status := schedmodels.AttendanceStatus(raw)
			if !status.Valid() {
				continue
			}
			studentID, err := strconv.ParseInt(key, 10, 64)
			if err != nil {
				return web.Errorf(http.StatusUnprocessableEntity, "ID siswa tidak valid.")
			}
			if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{
				StudentID: studentID, ClassID: form.ClassID, Date: on, PeriodID: form.PeriodID,
				Status: status, Note: form.Note, RecordedBy: recordedBy,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		if isUnprocessableLocal(err) {
			return fieldErrorLocal("statuses", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Absensi disimpan.")
}

func fieldErrorLocal(field, message string) *web.Response {
	errs := validation.Errors{}
	errs.Add(field, message)

	return web.Fail(&web.InputError{Fields: errs})
}

func isUnprocessableLocal(err error) bool {
	var webErr *web.Error

	return errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity
}

func unprocessableMessageLocal(err error) string {
	var webErr *web.Error
	if errors.As(err, &webErr) {
		return webErr.Message
	}

	return err.Error()
}
