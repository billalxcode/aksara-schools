package teacher

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	schedmodels "app/modules/scheduling/models"
)

type classIndexQuery struct {
	ClassID int64 `json:"class_id"`
}

var dayNames = [...]string{"", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}

// Classes renders the classes the teacher teaches with one roster.
func Classes(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	var params classIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", schoolID).
		WhereEq("teacher_id", teacher.ID).
		With("class", "subject", "period").
		OrderBy("day_of_week").
		OrderBy("period_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	classIDs := make([]int64, 0)
	seen := map[int64]bool{}
	subjectIDs := map[int64]bool{}
	for _, entry := range schedules {
		if !seen[entry.ClassID] {
			seen[entry.ClassID] = true
			classIDs = append(classIDs, entry.ClassID)
		}
		subjectIDs[entry.SubjectID] = true
	}

	classRows := make([]academicsmodels.Class, 0)
	if len(classIDs) > 0 {
		classRows, err = model.Query[academicsmodels.Class]().WhereIn("id", classIDs).OrderBy("display_name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	selected := params.ClassID
	if selected == 0 || !seen[selected] {
		selected = 0
		if len(classRows) > 0 {
			selected = classRows[0].ID
		}
	}

	classes := make([]inertia.Props, 0, len(classRows))
	for _, class := range classRows {
		slots := 0
		subjects := map[int64]bool{}
		for _, entry := range schedules {
			if entry.ClassID == class.ID {
				slots++
				subjects[entry.SubjectID] = true
			}
		}
		classes = append(classes, inertia.Props{
			"id": class.ID, "name": class.DisplayName, "slots": slots, "subjects": len(subjects),
		})
	}

	var selectedDetail inertia.Props
	if selected != 0 {
		class, ok := findClass(classRows, selected)
		if !ok {
			return web.Abort(http.StatusNotFound)
		}

		students, err := model.Query[peoplemodels.Student]().
			WhereEq("class_id", selected).
			WhereEq("status", peoplemodels.StudentStatusActive).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		records, err := model.Query[schedmodels.AttendanceRecord]().
			WhereEq("class_id", selected).
			WhereEq("date", date.Of(time.Now())).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		attendance := map[int64]string{}
		for _, record := range records {
			attendance[record.StudentID] = string(record.Status)
		}

		roster := make([]inertia.Props, 0, len(students))
		for _, student := range students {
			item := inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS}
			if status, ok := attendance[student.ID]; ok {
				item["attendance"] = status
			}
			roster = append(roster, item)
		}

		subjects := make([]string, 0)
		slots := make([]inertia.Props, 0)
		subjectSeen := map[int64]bool{}
		for _, entry := range schedules {
			if entry.ClassID != selected {
				continue
			}
			if entry.Subject != nil && !subjectSeen[entry.SubjectID] {
				subjectSeen[entry.SubjectID] = true
				subjects = append(subjects, entry.Subject.Name)
			}
			slot := inertia.Props{"id": entry.ID, "day": dayNames[entry.DayOfWeek], "dayOfWeek": entry.DayOfWeek}
			if entry.Subject != nil {
				slot["subject"] = entry.Subject.Name
			}
			if entry.Period != nil {
				slot["period"] = entry.Period.Name
				slot["startsAtMinute"] = entry.Period.StartsAtMinute
				slot["endsAtMinute"] = entry.Period.EndsAtMinute
			}
			slots = append(slots, slot)
		}

		homeroom, err := model.Query[peoplemodels.TeacherAssignment]().
			WhereEq("teacher_id", teacher.ID).
			WhereEq("class_id", selected).
			WhereEq("role", peoplemodels.AssignmentHomeroomTeacher).
			WhereNull("ended_on").
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		selectedDetail = inertia.Props{
			"id":       class.ID,
			"name":     class.DisplayName,
			"students": roster,
			"subjects": subjects,
			"slots":    slots,
			"homeroom": homeroom,
		}
	}

	return inertia.Render("Teacher/Classes/Index", inertia.Props{
		"classes":  classes,
		"selected": selectedDetail,
		"filters":  inertia.Props{"classId": selected},
		"stats": inertia.Props{
			"classes": len(classes), "slots": len(schedules), "subjects": len(subjectIDs),
		},
	})
}

func findClass(rows []academicsmodels.Class, id int64) (academicsmodels.Class, bool) {
	for _, row := range rows {
		if row.ID == id {
			return row, true
		}
	}

	return academicsmodels.Class{}, false
}
