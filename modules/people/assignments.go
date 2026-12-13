package people

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/people/models"
	"app/modules/platform"
)

// PermissionTeacherAssignmentsManage guards teacher assignments.
const PermissionTeacherAssignmentsManage = "people.teacher_assignments.manage"

// AssignmentInput describes one teaching assignment.
type AssignmentInput struct {
	TeacherID int64
	SubjectID int64
	ClassID   int64
	TermID    *int64
	Role      models.AssignmentRole
	StartedOn date.Date
}

// AssignTeacher creates an active assignment for the school in ctx.
func AssignTeacher(ctx context.Context, in AssignmentInput) (*models.TeacherAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := teacherRow(ctx, schoolID, in.TeacherID)
	if err != nil {
		return nil, err
	}
	if teacher.EmploymentStatus != models.EmploymentStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru tidak aktif.")
	}

	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", in.SubjectID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Mapel tidak ditemukan.")
		}

		return nil, err
	}

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", in.ClassID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	if in.TermID != nil {
		term, err := model.Query[academicsmodels.Term]().WhereEq("id", *in.TermID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
		if term.AcademicYearID != class.AcademicYearID {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Semester bukan milik tahun ajaran kelas.")
		}
	}

	role := in.Role
	if role == "" {
		role = models.AssignmentSubjectTeacher
	}
	if !role.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Role penugasan tidak valid.")
	}

	started := in.StartedOn
	if started.IsZero() {
		started = date.Of(date.Now(ctx))
	}

	duplicate, err := model.Query[models.TeacherAssignment]().
		WhereEq("teacher_id", teacher.ID).
		WhereEq("class_id", class.ID).
		WhereEq("subject_id", in.SubjectID).
		WhereEq("role", role).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penugasan aktif sudah ada.")
	}

	row := &models.TeacherAssignment{
		SchoolID:       schoolID,
		TeacherID:      teacher.ID,
		SubjectID:      in.SubjectID,
		ClassID:        class.ID,
		AcademicYearID: class.AcademicYearID,
		TermID:         in.TermID,
		Role:           role,
		StartedOn:      started,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Penugasan aktif sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// TeacherAssignments lists all of a teacher's assignments, newest first.
func TeacherAssignments(ctx context.Context, teacherID int64) ([]models.TeacherAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	teacher, err := teacherRow(ctx, schoolID, teacherID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.TeacherAssignment]().WhereEq("teacher_id", teacher.ID).OrderByDesc("id").Get(ctx)
}

// ClassAssignments lists the active assignments of one class.
func ClassAssignments(ctx context.Context, classID int64) ([]models.TeacherAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	class, err := model.Query[academicsmodels.Class]().WhereEq("id", classID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.TeacherAssignment]().
		WhereEq("class_id", class.ID).
		WhereNull("ended_on").
		OrderByDesc("id").
		Get(ctx)
}

// EndAssignment closes an active assignment.
func EndAssignment(ctx context.Context, id int64, endedOn date.Date) (*models.TeacherAssignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.TeacherAssignment]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Penugasan tidak ditemukan.")
		}

		return nil, err
	}
	if row.EndedOn != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penugasan sudah berakhir.")
	}

	ended := endedOn
	if ended.IsZero() {
		ended = date.Of(date.Now(ctx))
	}
	if ended.Before(row.StartedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal berakhir tidak valid.")
	}

	if err := model.Update(ctx, &row, db.Values{"ended_on": ended}); err != nil {
		return nil, err
	}

	return &row, nil
}
