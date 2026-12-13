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
	// PermissionHostelView guards reading hostel data.
	PermissionHostelView = "operations.hostel.view"
	// PermissionHostelManage guards changing rooms and residents.
	PermissionHostelManage = "operations.hostel.manage"
)

// HostelRoomInput describes a dormitory room.
type HostelRoomInput struct {
	Code     string
	Name     string
	Capacity int
	Gender   models.HostelGender
}

// ResidentInput describes a student moving into a room.
type ResidentInput struct {
	StudentID int64
	JoinedOn  date.Date
}

// CreateHostelRoom stores a room for the school in ctx.
func CreateHostelRoom(ctx context.Context, in HostelRoomInput) (*models.HostelRoom, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !libraryCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kamar tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kamar wajib diisi maksimal 100 karakter.")
	}
	if in.Capacity < 1 || in.Capacity > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas harus 1 sampai 100.")
	}

	gender := in.Gender
	if gender == "" {
		gender = models.HostelMixed
	}
	if !gender.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jenis kamar tidak valid.")
	}

	row := &models.HostelRoom{SchoolID: schoolID, Code: code, Name: name, Capacity: in.Capacity, Gender: gender, IsActive: true}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kamar sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// HostelRooms lists the school's rooms.
func HostelRooms(ctx context.Context) ([]models.HostelRoom, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.HostelRoom]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// AssignHostelResident places a student in a room within its capacity, or
// reactivates their previous stay.
func AssignHostelResident(ctx context.Context, roomID int64, in ResidentInput) (*models.HostelResident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	room, err := model.Query[models.HostelRoom]().WhereEq("id", roomID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kamar tidak ditemukan.")
		}

		return nil, err
	}
	if !room.IsActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kamar tidak aktif.")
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
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal masuk tidak boleh di masa depan.")
	}

	existing, err := model.Query[models.HostelResident]().
		WhereEq("room_id", room.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if existing.Status == models.MemberActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah menempati kamar ini.")
	}

	occupied, err := model.Query[models.HostelResident]().
		WhereEq("room_id", room.ID).
		WhereEq("status", models.MemberActive).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	if occupied >= room.Capacity {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kamar sudah penuh.")
	}

	if existing.ID != 0 {
		if err := model.Update(ctx, &existing, db.Values{"joined_on": joined, "left_on": nil, "status": models.MemberActive}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.HostelResident{
		SchoolID: schoolID, RoomID: room.ID, StudentID: student.ID, JoinedOn: joined, Status: models.MemberActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah menempati kamar ini.")
		}

		return nil, err
	}

	return row, nil
}

// RemoveHostelResident ends a student's stay in a room.
func RemoveHostelResident(ctx context.Context, roomID, studentID int64, leftOn date.Date) (*models.HostelResident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.HostelResident]().
		WhereEq("school_id", schoolID).
		WhereEq("room_id", roomID).
		WhereEq("student_id", studentID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Penghuni tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != models.MemberActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penghuni sudah keluar.")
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

// HostelResidents lists a room's residents, active and former.
func HostelResidents(ctx context.Context, roomID int64) ([]models.HostelResident, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	room, err := model.Query[models.HostelRoom]().WhereEq("id", roomID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kamar tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.HostelResident]().WhereEq("room_id", room.ID).OrderBy("joined_on").OrderBy("id").Get(ctx)
}
