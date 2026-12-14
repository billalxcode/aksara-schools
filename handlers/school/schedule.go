package school

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
)

type scheduleIndexQuery struct {
	ClassID   int64 `json:"class_id"`
	TeacherID int64 `json:"teacher_id"`
}

// ScheduleForm is the create body for one timetable slot.
type ScheduleForm struct {
	ClassID   int64 `json:"class_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherID int64 `json:"teacher_id"`
	PeriodID  int64 `json:"period_id"`
	DayOfWeek int   `json:"day_of_week"`
}

// Rules validates the slot body.
func (f *ScheduleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DayOfWeek, rule.Required, rule.Min(1), rule.Max(7)),
	)
}

// Schedule renders the weekly timetable grid.
func Schedule(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params scheduleIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	classes, err := model.Query[academicsmodels.Class]().WhereEq("school_id", school.ID).OrderBy("display_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	teachers, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	periods, err := model.Query[schedmodels.TimetablePeriod]().WhereEq("school_id", school.ID).OrderBy("sequence").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	selectedClass := params.ClassID
	if selectedClass == 0 && len(classes) > 0 {
		selectedClass = classes[0].ID
	}

	query := model.Query[schedmodels.Schedule]().WhereEq("school_id", school.ID)
	if selectedClass != 0 {
		query = query.WhereEq("class_id", selectedClass)
	}
	if params.TeacherID != 0 {
		query = query.WhereEq("teacher_id", params.TeacherID)
	}

	entries, err := query.With("subject", "period").OrderBy("day_of_week").OrderBy("period_id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	teacherNames := make(map[int64]string, len(teachers))
	for _, teacher := range teachers {
		teacherNames[teacher.ID] = teacher.Name
	}

	entryProps := make([]inertia.Props, 0, len(entries))
	subjectIDs := map[int64]bool{}
	teacherIDs := map[int64]bool{}
	for _, entry := range entries {
		item := inertia.Props{
			"id":        entry.ID,
			"dayOfWeek": entry.DayOfWeek,
			"periodId":  entry.PeriodID,
			"subjectId": entry.SubjectID,
			"teacherId": entry.TeacherID,
			"classId":   entry.ClassID,
			"teacher":   teacherNames[entry.TeacherID],
		}
		if entry.Subject != nil {
			item["subject"] = entry.Subject.Name
			item["subjectCode"] = entry.Subject.Code
		}
		if entry.Period != nil {
			item["period"] = entry.Period.Name
		}
		entryProps = append(entryProps, item)
		subjectIDs[entry.SubjectID] = true
		teacherIDs[entry.TeacherID] = true
	}

	classOptions := make([]inertia.Props, 0, len(classes))
	for _, class := range classes {
		classOptions = append(classOptions, inertia.Props{"id": class.ID, "name": class.DisplayName})
	}
	teacherOptions := make([]inertia.Props, 0, len(teachers))
	for _, teacher := range teachers {
		teacherOptions = append(teacherOptions, inertia.Props{"id": teacher.ID, "name": teacher.Name})
	}
	subjectOptions := make([]inertia.Props, 0, len(subjects))
	for _, subject := range subjects {
		subjectOptions = append(subjectOptions, inertia.Props{"id": subject.ID, "name": subject.Name, "code": subject.Code})
	}

	return inertia.Render("School/Admin/Scheduling/Schedule/Index", inertia.Props{
		"classes":  classOptions,
		"teachers": teacherOptions,
		"subjects": subjectOptions,
		"periods":  periods,
		"entries":  entryProps,
		"filters":  inertia.Props{"classId": selectedClass, "teacherId": params.TeacherID},
		"stats":    inertia.Props{"slots": len(entries), "subjects": len(subjectIDs), "teachers": len(teacherIDs)},
	})
}

// StoreSchedule adds one slot, rejecting class or teacher conflicts.
func StoreSchedule(r *web.Request) *web.Response {
	form, err := r.Validate[ScheduleForm]()
	if err != nil {
		return web.Fail(err)
	}

	switch {
	case form.ClassID == 0:
		return fieldError("class_id", "Kelas wajib dipilih.")
	case form.SubjectID == 0:
		return fieldError("subject_id", "Mapel wajib dipilih.")
	case form.TeacherID == 0:
		return fieldError("teacher_id", "Guru wajib dipilih.")
	case form.PeriodID == 0:
		return fieldError("period_id", "Period wajib dipilih.")
	}

	_, err = scheduling.CreateSchedule(r, scheduling.ScheduleInput{
		ClassID:   form.ClassID,
		SubjectID: form.SubjectID,
		TeacherID: form.TeacherID,
		PeriodID:  form.PeriodID,
		DayOfWeek: form.DayOfWeek,
	})
	if err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return fieldError("period_id", webErr.Message)
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Slot jadwal ditambahkan.")
}

// DestroySchedule removes one slot.
func DestroySchedule(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("schedule"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := scheduling.DeleteSchedule(r, id); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Slot jadwal dihapus.")
}
