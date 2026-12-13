package operations

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/operations/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionExtracurricularView guards reading activities.
	PermissionExtracurricularView = "operations.extracurricular.view"
	// PermissionExtracurricularManage guards changing activities and members.
	PermissionExtracurricularManage = "operations.extracurricular.manage"
)

var activityCategoryPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// ExtracurricularInput describes a club or team.
type ExtracurricularInput struct {
	Name        string
	Description string
	Category    string
	AdvisorID   *int64
}

// MembershipInput describes a student joining an activity.
type MembershipInput struct {
	StudentID int64
	JoinedOn  date.Date
}

// CreateExtracurricular stores an activity for the school in ctx.
func CreateExtracurricular(ctx context.Context, in ExtracurricularInput) (*models.Extracurricular, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama aktivitas wajib diisi maksimal 100 karakter.")
	}

	description, err := optionalText(in.Description, 5000, "Deskripsi")
	if err != nil {
		return nil, err
	}

	category, err := optionalText(in.Category, 60, "Kategori")
	if err != nil {
		return nil, err
	}
	if category != nil && !activityCategoryPattern.MatchString(*category) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kategori tidak valid.")
	}

	if in.AdvisorID != nil {
		advisor, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *in.AdvisorID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Penasihat tidak ditemukan.")
			}

			return nil, err
		}
		if advisor.EmploymentStatus != peoplemodels.EmploymentStatusActive {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Penasihat tidak aktif.")
		}
	}

	row := &models.Extracurricular{
		SchoolID:    schoolID,
		Name:        name,
		Description: description,
		Category:    category,
		AdvisorID:   in.AdvisorID,
		Status:      models.ActivityActive,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// Extracurriculars lists the school's activities.
func Extracurriculars(ctx context.Context) ([]models.Extracurricular, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Extracurricular]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}

// JoinExtracurricular adds a student or reactivates their left membership.
func JoinExtracurricular(ctx context.Context, activityID int64, in MembershipInput) (*models.ExtracurricularMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	activity, err := model.Query[models.Extracurricular]().WhereEq("id", activityID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Aktivitas tidak ditemukan.")
		}

		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	joined := in.JoinedOn
	if joined.IsZero() {
		joined = date.Of(date.Now(ctx))
	}
	if joined.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal gabung tidak boleh di masa depan.")
	}

	existing, err := model.Query[models.ExtracurricularMember]().
		WhereEq("extracurricular_id", activity.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	if existing.Status == models.MemberActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah menjadi anggota.")
	}
	if existing.ID != 0 {
		if err := model.Update(ctx, &existing, db.Values{
			"joined_on": joined,
			"left_on":   nil,
			"status":    models.MemberActive,
		}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.ExtracurricularMember{
		SchoolID:          schoolID,
		ExtracurricularID: activity.ID,
		StudentID:         student.ID,
		JoinedOn:          joined,
		Status:            models.MemberActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah menjadi anggota.")
		}

		return nil, err
	}

	return row, nil
}

// LeaveExtracurricular marks a membership as left.
func LeaveExtracurricular(ctx context.Context, activityID, studentID int64, leftOn date.Date) (*models.ExtracurricularMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.ExtracurricularMember]().
		WhereEq("school_id", schoolID).
		WhereEq("extracurricular_id", activityID).
		WhereEq("student_id", studentID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Keanggotaan tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != models.MemberActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Keanggotaan sudah tidak aktif.")
	}

	left := leftOn
	if left.IsZero() {
		left = date.Of(date.Now(ctx))
	}
	if left.Before(row.JoinedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal keluar tidak valid.")
	}

	if err := model.Update(ctx, &row, db.Values{
		"left_on": left,
		"status":  models.MemberLeft,
	}); err != nil {
		return nil, err
	}

	return &row, nil
}

// ExtracurricularMembers lists an activity's memberships, active and left.
func ExtracurricularMembers(ctx context.Context, activityID int64) ([]models.ExtracurricularMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	activity, err := model.Query[models.Extracurricular]().WhereEq("id", activityID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Aktivitas tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.ExtracurricularMember]().
		WhereEq("extracurricular_id", activity.ID).
		OrderBy("joined_on").
		OrderBy("id").
		Get(ctx)
}
