package people

import (
	"context"
	"fmt"
	"net/http"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/people/models"
	"app/modules/platform"
)

// PermissionAdmissionsManage guards admission periods and applications.
const PermissionAdmissionsManage = "people.admissions.manage"

var guardianPhonePattern = regexp.MustCompile(`^[0-9 +()-]+$`)

// AdmissionPeriodInput describes a registration window.
type AdmissionPeriodInput struct {
	AcademicYearID int64
	GradeLevelID   int64
	Name           string
	OpensAt        time.Time
	ClosesAt       time.Time
	Capacity       int
}

// ApplicationInput describes a prospective student and their guardian.
type ApplicationInput struct {
	StudentName    string
	Gender         models.Gender
	DateOfBirth    date.Date
	GuardianName   string
	GuardianEmail  string
	GuardianPhone  string
	Address        string
	PreviousSchool string
}

// CreateAdmissionPeriod stores a window for the school in ctx.
func CreateAdmissionPeriod(ctx context.Context, in AdmissionPeriodInput) (*models.AdmissionPeriod, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", in.AcademicYearID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}
	if _, err := model.Query[academicsmodels.GradeLevel]().WhereEq("id", in.GradeLevelID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Grade level tidak ditemukan.")
		}

		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama periode wajib diisi maksimal 100 karakter.")
	}
	if in.OpensAt.IsZero() || in.ClosesAt.IsZero() || !in.ClosesAt.After(in.OpensAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu periode tidak valid.")
	}
	if in.Capacity < 1 || in.Capacity > 1000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas harus 1 sampai 1000.")
	}

	row := &models.AdmissionPeriod{
		SchoolID:       schoolID,
		AcademicYearID: in.AcademicYearID,
		GradeLevelID:   in.GradeLevelID,
		Name:           name,
		OpensAt:        in.OpensAt.UTC(),
		ClosesAt:       in.ClosesAt.UTC(),
		Capacity:       in.Capacity,
		Status:         models.PeriodStatusOpen,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// AdmissionPeriods lists the school's periods, newest first.
func AdmissionPeriods(ctx context.Context) ([]models.AdmissionPeriod, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AdmissionPeriod]().
		WhereEq("school_id", schoolID).
		OrderByDesc("opens_at").
		OrderByDesc("id").
		Get(ctx)
}

// SubmitApplication records a draft application in an open period and assigns
// its number.
func SubmitApplication(ctx context.Context, periodID int64, in ApplicationInput) (*models.AdmissionApplication, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	period, err := model.Query[models.AdmissionPeriod]().
		WhereEq("id", periodID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Periode pendaftaran tidak ditemukan.")
		}

		return nil, err
	}
	if period.Status != models.PeriodStatusOpen {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Periode pendaftaran tidak aktif.")
	}

	now := date.Now(ctx).UTC()
	if now.Before(period.OpensAt) || now.After(period.ClosesAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Di luar periode pendaftaran.")
	}

	studentName := strings.TrimSpace(in.StudentName)
	if studentName == "" || len(studentName) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama siswa wajib diisi maksimal 150 karakter.")
	}
	if !in.Gender.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jenis kelamin tidak valid.")
	}
	if in.DateOfBirth.IsZero() || in.DateOfBirth.After(date.Of(now)) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lahir tidak valid.")
	}

	guardianName := strings.TrimSpace(in.GuardianName)
	if guardianName == "" || len(guardianName) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama wali wajib diisi maksimal 150 karakter.")
	}
	guardianEmail := strings.ToLower(strings.TrimSpace(in.GuardianEmail))
	if address, err := mail.ParseAddress(guardianEmail); err != nil || address.Address != guardianEmail || len(guardianEmail) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Email wali tidak valid.")
	}
	guardianPhone := strings.TrimSpace(in.GuardianPhone)
	if len(guardianPhone) > 30 || !guardianPhonePattern.MatchString(guardianPhone) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Telepon wali tidak valid.")
	}

	address, err := optionalText("Alamat", in.Address, 500)
	if err != nil {
		return nil, err
	}
	previousSchool, err := optionalText("Sekolah asal", in.PreviousSchool, 150)
	if err != nil {
		return nil, err
	}

	firstYear := period.OpensAt.Year()
	if year, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", period.AcademicYearID).First(ctx); err == nil {
		if prefix, _, ok := strings.Cut(year.Label, "/"); ok {
			if parsed, err := strconv.Atoi(prefix); err == nil {
				firstYear = parsed
			}
		}
	}

	var application *models.AdmissionApplication
	err = db.Transaction(ctx, func(ctx context.Context) error {
		application = &models.AdmissionApplication{
			SchoolID:          schoolID,
			AdmissionPeriodID: period.ID,
			StudentName:       studentName,
			Gender:            in.Gender,
			DateOfBirth:       in.DateOfBirth,
			GuardianName:      guardianName,
			GuardianEmail:     guardianEmail,
			GuardianPhone:     guardianPhone,
			Address:           address,
			PreviousSchool:    previousSchool,
			Status:            models.ApplicationDraft,
		}
		if err := model.Create(ctx, application); err != nil {
			return err
		}

		number := fmt.Sprintf("ADM-%d-%06d", firstYear, application.ID)

		return model.Update(ctx, application, db.Values{"application_number": number})
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nomor aplikasi sudah dipakai.")
		}

		return nil, err
	}

	return application, nil
}

// applicationTransitions is the allowed status machine for this phase.
var applicationTransitions = map[models.ApplicationStatus][]models.ApplicationStatus{
	models.ApplicationDraft:            {models.ApplicationSubmitted, models.ApplicationWithdrawn},
	models.ApplicationSubmitted:        {models.ApplicationDocumentsPending, models.ApplicationVerification, models.ApplicationRejected, models.ApplicationWithdrawn},
	models.ApplicationDocumentsPending: {models.ApplicationVerification, models.ApplicationRejected, models.ApplicationWithdrawn},
	models.ApplicationVerification:     {models.ApplicationWaitlisted, models.ApplicationAccepted, models.ApplicationRejected, models.ApplicationWithdrawn},
	models.ApplicationWaitlisted:       {models.ApplicationAccepted, models.ApplicationRejected, models.ApplicationWithdrawn},
	models.ApplicationAccepted:         {models.ApplicationOffered, models.ApplicationWithdrawn},
	models.ApplicationOffered:          {models.ApplicationOfferAccepted, models.ApplicationOfferDeclined, models.ApplicationExpired, models.ApplicationWithdrawn},
	models.ApplicationOfferAccepted:    {models.ApplicationEnrolled, models.ApplicationWithdrawn},
	models.ApplicationOfferDeclined:    {models.ApplicationArchived},
	models.ApplicationRejected:         {models.ApplicationArchived},
	models.ApplicationEnrolled:         {models.ApplicationArchived},
	models.ApplicationWithdrawn:        {models.ApplicationArchived},
	models.ApplicationExpired:          {models.ApplicationArchived},
}

// SetApplicationStatus moves an application along the status machine. It
// refuses accepting when the period is at capacity.
func SetApplicationStatus(ctx context.Context, applicationID int64, status models.ApplicationStatus) (*models.AdmissionApplication, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	application, err := model.Query[models.AdmissionApplication]().
		WhereEq("id", applicationID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Aplikasi tidak ditemukan.")
		}

		return nil, err
	}

	if !status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status aplikasi tidak valid.")
	}
	if !slices.Contains(applicationTransitions[application.Status], status) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Transisi status tidak valid.")
	}

	if status == models.ApplicationAccepted {
		period, err := model.Query[models.AdmissionPeriod]().
			WhereEq("id", application.AdmissionPeriodID).
			WhereEq("school_id", schoolID).
			First(ctx)
		if err != nil {
			return nil, err
		}

		used, err := model.Query[models.AdmissionApplication]().
			WhereEq("admission_period_id", period.ID).
			WhereIn("status", []models.ApplicationStatus{
				models.ApplicationAccepted,
				models.ApplicationOffered,
				models.ApplicationOfferAccepted,
				models.ApplicationEnrolled,
			}).
			Count(ctx)
		if err != nil {
			return nil, err
		}
		if used >= period.Capacity {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas periode penuh.")
		}
	}

	now := date.Now(ctx).UTC()
	values := db.Values{"status": status}
	if status == models.ApplicationSubmitted && application.SubmittedAt == nil {
		values["submitted_at"] = now
	}
	switch status {
	case models.ApplicationAccepted, models.ApplicationRejected, models.ApplicationWaitlisted:
		values["decided_at"] = now
	}

	if err := model.Update(ctx, &application, values); err != nil {
		return nil, err
	}

	return &application, nil
}

// Applications lists the school's applications, optionally by period and
// status, newest first.
func Applications(ctx context.Context, periodID int64, status models.ApplicationStatus) ([]models.AdmissionApplication, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.AdmissionApplication]().WhereEq("school_id", schoolID)
	if periodID != 0 {
		if _, err := model.Query[models.AdmissionPeriod]().
			WhereEq("id", periodID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Periode pendaftaran tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("admission_period_id", periodID)
	}
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status aplikasi tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("id").Get(ctx)
}

func optionalText(label, value string, max int) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", label, max)
	}

	return &value, nil
}
