package operations

import (
	"context"
	"net/http"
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
	// PermissionTransportationView guards reading transport data.
	PermissionTransportationView = "operations.transportation.view"
	// PermissionTransportationManage guards changing routes and members.
	PermissionTransportationManage = "operations.transportation.manage"
)

// RouteInput describes a transport route.
type RouteInput struct {
	Code        string
	Name        string
	Description string
}

// StopInput describes a stop on a route.
type StopInput struct {
	Name     string
	Sequence int
	Address  string
}

// TransportMemberInput describes a student joining a route.
type TransportMemberInput struct {
	StudentID int64
	StopID    *int64
	JoinedOn  date.Date
}

// CreateTransportRoute stores a route for the school in ctx.
func CreateTransportRoute(ctx context.Context, in RouteInput) (*models.TransportRoute, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !libraryCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode rute tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama rute wajib diisi maksimal 100 karakter.")
	}
	description := strings.TrimSpace(in.Description)
	if len(description) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 2000 karakter.")
	}
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	row := &models.TransportRoute{SchoolID: schoolID, Code: code, Name: name, Description: descriptionPtr, IsActive: true}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode rute sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// TransportRoutes lists the school's routes.
func TransportRoutes(ctx context.Context) ([]models.TransportRoute, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.TransportRoute]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// AddTransportStop appends an ordered stop to a route.
func AddTransportStop(ctx context.Context, routeID int64, in StopInput) (*models.TransportStop, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	route, err := model.Query[models.TransportRoute]().WhereEq("id", routeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rute tidak ditemukan.")
		}

		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama halte wajib diisi maksimal 100 karakter.")
	}
	if in.Sequence < 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan halte minimal 1.")
	}
	address := strings.TrimSpace(in.Address)
	if len(address) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alamat maksimal 255 karakter.")
	}
	var addressPtr *string
	if address != "" {
		addressPtr = &address
	}

	row := &models.TransportStop{SchoolID: schoolID, RouteID: route.ID, Name: name, Sequence: in.Sequence, Address: addressPtr}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan halte sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// TransportStops lists a route's stops in order.
func TransportStops(ctx context.Context, routeID int64) ([]models.TransportStop, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	route, err := model.Query[models.TransportRoute]().WhereEq("id", routeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rute tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.TransportStop]().WhereEq("route_id", route.ID).OrderBy("sequence").Get(ctx)
}

// JoinTransport adds a student to a route or reactivates their left
// membership.
func JoinTransport(ctx context.Context, routeID int64, in TransportMemberInput) (*models.TransportMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	route, err := model.Query[models.TransportRoute]().WhereEq("id", routeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rute tidak ditemukan.")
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

	if in.StopID != nil {
		if _, err := model.Query[models.TransportStop]().WhereEq("id", *in.StopID).WhereEq("route_id", route.ID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Halte tidak ditemukan pada rute ini.")
			}

			return nil, err
		}
	}

	joined := in.JoinedOn
	if joined.IsZero() {
		joined = date.Of(date.Now(ctx))
	}
	if joined.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal gabung tidak boleh di masa depan.")
	}

	existing, err := model.Query[models.TransportMember]().
		WhereEq("route_id", route.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	if existing.Status == models.MemberActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah terdaftar pada rute ini.")
	}
	if existing.ID != 0 {
		if err := model.Update(ctx, &existing, db.Values{
			"joined_on": joined,
			"left_on":   nil,
			"stop_id":   in.StopID,
			"status":    models.MemberActive,
		}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.TransportMember{
		SchoolID:  schoolID,
		RouteID:   route.ID,
		StudentID: student.ID,
		StopID:    in.StopID,
		JoinedOn:  joined,
		Status:    models.MemberActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah terdaftar pada rute ini.")
		}

		return nil, err
	}

	return row, nil
}

// LeaveTransport marks a student's route membership as left.
func LeaveTransport(ctx context.Context, routeID, studentID int64, leftOn date.Date) (*models.TransportMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.TransportMember]().
		WhereEq("school_id", schoolID).
		WhereEq("route_id", routeID).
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

	if err := model.Update(ctx, &row, db.Values{"left_on": left, "status": models.MemberLeft}); err != nil {
		return nil, err
	}

	return &row, nil
}

// TransportMembers lists a route's memberships, active and left.
func TransportMembers(ctx context.Context, routeID int64) ([]models.TransportMember, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	route, err := model.Query[models.TransportRoute]().WhereEq("id", routeID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rute tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.TransportMember]().WhereEq("route_id", route.ID).OrderBy("joined_on").OrderBy("id").Get(ctx)
}
