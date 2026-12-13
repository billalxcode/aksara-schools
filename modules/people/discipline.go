package people

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/people/models"
	"app/modules/platform"
)

var disciplineKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

const (
	// PermissionDisciplineView guards reading discipline records.
	PermissionDisciplineView = "people.discipline.view"
	// PermissionDisciplineManage guards recording and resolving incidents.
	PermissionDisciplineManage = "people.discipline.manage"
)

// DisciplineCategoryInput describes a violation category.
type DisciplineCategoryInput struct {
	Code     string
	Name     string
	Severity models.IncidentSeverity
	Points   int
}

// IncidentInput describes a reported violation.
type IncidentInput struct {
	StudentID   int64
	CategoryID  int64
	OccurredOn  date.Date
	Description string
	ReportedBy  *int64
}

// DisciplineSummary aggregates one student's incidents.
type DisciplineSummary struct {
	Points int `json:"points"`
	Open   int `json:"open"`
	Total  int `json:"total"`
}

// CreateDisciplineCategory stores a category for the school in ctx.
func CreateDisciplineCategory(ctx context.Context, in DisciplineCategoryInput) (*models.DisciplineCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !disciplineKeyPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kategori wajib diisi maksimal 100 karakter.")
	}

	severity := in.Severity
	if severity == "" {
		severity = models.IncidentSeverityMinor
	}
	if !severity.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Severity tidak valid.")
	}

	if in.Points < 0 || in.Points > 1000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Poin harus 0 sampai 1000.")
	}

	row := &models.DisciplineCategory{
		SchoolID: schoolID,
		Code:     code,
		Name:     name,
		Severity: severity,
		Points:   in.Points,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// DisciplineCategories lists the school's categories.
func DisciplineCategories(ctx context.Context) ([]models.DisciplineCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.DisciplineCategory]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// RecordIncident stores a violation with the category's points snapshot.
func RecordIncident(ctx context.Context, in IncidentInput) (*models.DisciplineIncident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, in.StudentID)
	if err != nil {
		return nil, err
	}

	category, err := model.Query[models.DisciplineCategory]().WhereEq("id", in.CategoryID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kategori tidak ditemukan.")
		}

		return nil, err
	}

	if in.OccurredOn.IsZero() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal kejadian wajib diisi.")
	}
	if in.OccurredOn.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal kejadian tidak boleh di masa depan.")
	}

	description := strings.TrimSpace(in.Description)
	if description == "" || len(description) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi wajib diisi maksimal 5000 karakter.")
	}

	row := &models.DisciplineIncident{
		SchoolID:    schoolID,
		StudentID:   student.ID,
		CategoryID:  category.ID,
		ReportedBy:  in.ReportedBy,
		OccurredOn:  in.OccurredOn,
		Description: description,
		Points:      category.Points,
		Status:      models.IncidentStatusOpen,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// Incidents lists incidents, optionally for one student and status, newest
// first.
func Incidents(ctx context.Context, studentID int64, status models.IncidentStatus) ([]models.DisciplineIncident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.DisciplineIncident]().WhereEq("school_id", schoolID)
	if studentID != 0 {
		student, err := studentRow(ctx, schoolID, studentID)
		if err != nil {
			return nil, err
		}
		query = query.WhereEq("student_id", student.ID)
	}
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("occurred_on").OrderByDesc("id").Get(ctx)
}

// ResolveIncident records the action taken and closes an open incident.
func ResolveIncident(ctx context.Context, id int64, action string, resolvedBy *int64) (*models.DisciplineIncident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	action = strings.TrimSpace(action)
	if action == "" || len(action) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tindakan wajib diisi maksimal 2000 karakter.")
	}

	row, err := model.Query[models.DisciplineIncident]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Insiden tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != models.IncidentStatusOpen {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Insiden sudah diselesaikan.")
	}

	if err := model.Update(ctx, &row, db.Values{
		"action_taken": action,
		"status":       models.IncidentStatusResolved,
		"resolved_at":  date.Now(ctx).UTC(),
		"resolved_by":  resolvedBy,
	}); err != nil {
		return nil, err
	}

	return &row, nil
}

// DisciplineSummaryOf totals one student's points and open incidents.
func DisciplineSummaryOf(ctx context.Context, studentID int64) (DisciplineSummary, error) {
	var summary DisciplineSummary

	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return summary, err
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return summary, err
	}

	rows, err := model.Query[models.DisciplineIncident]().WhereEq("student_id", student.ID).Get(ctx)
	if err != nil {
		return summary, err
	}

	for _, row := range rows {
		summary.Points += row.Points
		summary.Total++
		if row.Status == models.IncidentStatusOpen {
			summary.Open++
		}
	}

	return summary, nil
}
