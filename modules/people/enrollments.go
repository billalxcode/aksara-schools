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

// PermissionEnrollmentsManage guards placing, transferring, and withdrawing
// students.
const PermissionEnrollmentsManage = "people.enrollments.manage"

// EnrollmentInput describes a new enrollment.
type EnrollmentInput struct {
	Type      models.EnrollmentType
	StartedOn date.Date
}

// EnrollStudent places a student in a class for that class's academic year.
func EnrollStudent(ctx context.Context, studentID, classID int64, in EnrollmentInput) (*models.Enrollment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}
	class, err := classOfSchool(ctx, schoolID, classID)
	if err != nil {
		return nil, err
	}

	enrollmentType := in.Type
	if enrollmentType == "" {
		enrollmentType = models.EnrollmentTypeNew
	}
	if !enrollmentType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe enrollment tidak valid.")
	}

	started := in.StartedOn
	if started.IsZero() {
		started = date.Of(date.Now(ctx))
	}

	if err := ensureCapacity(ctx, class); err != nil {
		return nil, err
	}

	active, err := model.Query[models.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", class.AcademicYearID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah terdaftar aktif pada tahun ajaran ini.")
	}

	row := &models.Enrollment{
		SchoolID:       schoolID,
		StudentID:      student.ID,
		ClassID:        class.ID,
		AcademicYearID: class.AcademicYearID,
		Type:           enrollmentType,
		Status:         models.EnrollmentStatusEnrolled,
		StartedOn:      started,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah terdaftar aktif pada tahun ajaran ini.")
		}

		return nil, err
	}

	if err := model.Update(ctx, student, db.Values{"class_id": class.ID}); err != nil {
		return nil, err
	}

	return row, nil
}

// TransferClass ends an active enrollment and starts a transfer_in row in
// another class of the same academic year.
func TransferClass(ctx context.Context, enrollmentID, newClassID int64, effectiveOn date.Date) (*models.Enrollment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	current, err := enrollmentRow(ctx, schoolID, enrollmentID)
	if err != nil {
		return nil, err
	}
	if current.EndedOn != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Enrollment tidak aktif.")
	}

	class, err := classOfSchool(ctx, schoolID, newClassID)
	if err != nil {
		return nil, err
	}
	if class.AcademicYearID != current.AcademicYearID {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Transfer kelas harus pada tahun ajaran yang sama.")
	}

	effective := effectiveOn
	if effective.IsZero() {
		effective = date.Of(date.Now(ctx))
	}
	if effective.Before(current.StartedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal efektif tidak valid.")
	}

	if err := ensureCapacity(ctx, class); err != nil {
		return nil, err
	}

	var created *models.Enrollment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, current, db.Values{
			"ended_on": effective,
			"status":   models.EnrollmentStatusTransferredOut,
		}); err != nil {
			return err
		}

		created = &models.Enrollment{
			SchoolID:       schoolID,
			StudentID:      current.StudentID,
			ClassID:        class.ID,
			AcademicYearID: class.AcademicYearID,
			Type:           models.EnrollmentTypeTransferIn,
			Status:         models.EnrollmentStatusEnrolled,
			StartedOn:      effective,
		}
		if err := model.Create(ctx, created); err != nil {
			return err
		}

		student, err := studentRow(ctx, schoolID, current.StudentID)
		if err != nil {
			return err
		}

		return model.Update(ctx, student, db.Values{"class_id": class.ID})
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

// WithdrawStudent ends an active enrollment as withdrawn.
func WithdrawStudent(ctx context.Context, enrollmentID int64, effectiveOn date.Date) (*models.Enrollment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	current, err := enrollmentRow(ctx, schoolID, enrollmentID)
	if err != nil {
		return nil, err
	}
	if current.EndedOn != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Enrollment tidak aktif.")
	}

	effective := effectiveOn
	if effective.IsZero() {
		effective = date.Of(date.Now(ctx))
	}
	if effective.Before(current.StartedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal efektif tidak valid.")
	}

	if err := model.Update(ctx, current, db.Values{
		"ended_on": effective,
		"status":   models.EnrollmentStatusWithdrawn,
	}); err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, current.StudentID)
	if err != nil {
		return nil, err
	}
	if err := model.Update(ctx, student, db.Values{"class_id": nil}); err != nil {
		return nil, err
	}

	return current, nil
}

// Enrollments lists the active enrollments of one class.
func Enrollments(ctx context.Context, classID int64) ([]models.Enrollment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	class, err := classOfSchool(ctx, schoolID, classID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Enrollment]().
		WhereEq("class_id", class.ID).
		WhereNull("ended_on").
		OrderByDesc("id").
		Get(ctx)
}

// StudentEnrollments lists a student's enrollment history, newest first.
func StudentEnrollments(ctx context.Context, studentID int64) ([]models.Enrollment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Enrollment]().WhereEq("student_id", student.ID).OrderByDesc("id").Get(ctx)
}

func ensureCapacity(ctx context.Context, class academicsmodels.Class) error {
	used, err := model.Query[models.Enrollment]().WhereEq("class_id", class.ID).WhereNull("ended_on").Count(ctx)
	if err != nil {
		return err
	}
	if used >= class.Capacity {
		return web.Errorf(http.StatusUnprocessableEntity, "Kelas sudah penuh.")
	}

	return nil
}

func classOfSchool(ctx context.Context, schoolID, classID int64) (academicsmodels.Class, error) {
	class, err := model.Query[academicsmodels.Class]().WhereEq("id", classID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return class, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return class, err
	}

	return class, nil
}

func enrollmentRow(ctx context.Context, schoolID, id int64) (*models.Enrollment, error) {
	row, err := model.Query[models.Enrollment]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Enrollment tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
