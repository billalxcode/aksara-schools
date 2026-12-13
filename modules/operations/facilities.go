package operations

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/operations/models"
	"app/modules/platform"
)

const (
	// PermissionFacilitiesView guards reading facilities.
	PermissionFacilitiesView = "operations.facilities.view"
	// PermissionFacilitiesManage guards changing facilities and reservations.
	PermissionFacilitiesManage = "operations.facilities.manage"
)

// FacilityInput describes a room.
type FacilityInput struct {
	Code     string
	Name     string
	Type     models.FacilityType
	Capacity int
	Location string
}

// FacilityFilter narrows a facility list.
type FacilityFilter struct {
	Type   models.FacilityType
	Status models.FacilityStatus
}

// ReservationInput describes a room booking.
type ReservationInput struct {
	FacilityID int64
	Title      string
	Purpose    string
	StartsAt   time.Time
	EndsAt     time.Time
	BookedBy   *int64
}

// CreateFacility stores a room for the school in ctx.
func CreateFacility(ctx context.Context, in FacilityInput) (*models.Facility, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !libraryCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode ruang tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama ruang wajib diisi maksimal 100 karakter.")
	}

	facilityType := in.Type
	if facilityType == "" {
		facilityType = models.FacilityOther
	}
	if !facilityType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe ruang tidak valid.")
	}

	if in.Capacity < 0 || in.Capacity > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas harus 0 sampai 5000.")
	}

	location := strings.TrimSpace(in.Location)
	if len(location) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lokasi maksimal 150 karakter.")
	}
	var locationPtr *string
	if location != "" {
		locationPtr = &location
	}

	row := &models.Facility{
		SchoolID: schoolID,
		Code:     code,
		Name:     name,
		Type:     facilityType,
		Capacity: in.Capacity,
		Location: locationPtr,
		Status:   models.FacilityActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode ruang sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Facilities lists the school's rooms, optionally filtered.
func Facilities(ctx context.Context, filter FacilityFilter) ([]models.Facility, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Facility]().WhereEq("school_id", schoolID)
	if filter.Type != "" {
		query = query.WhereEq("type", filter.Type)
	}
	if filter.Status != "" {
		query = query.WhereEq("status", filter.Status)
	}

	return query.OrderBy("name").OrderBy("id").Get(ctx)
}

// ReserveFacility books an active room without overlapping another scheduled
// booking.
func ReserveFacility(ctx context.Context, in ReservationInput) (*models.FacilityReservation, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	facility, err := model.Query[models.Facility]().WhereEq("id", in.FacilityID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Ruang tidak ditemukan.")
		}

		return nil, err
	}
	if facility.Status != models.FacilityActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Ruang tidak tersedia.")
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	purpose := strings.TrimSpace(in.Purpose)
	if len(purpose) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tujuan maksimal 2000 karakter.")
	}
	var purposePtr *string
	if purpose != "" {
		purposePtr = &purpose
	}

	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.EndsAt.After(in.StartsAt) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Waktu reservasi tidak valid.")
	}

	overlap, err := model.Query[models.FacilityReservation]().
		WhereEq("facility_id", facility.ID).
		WhereEq("status", models.ReservationScheduled).
		Where("starts_at", "<", in.EndsAt.UTC()).
		Where("ends_at", ">", in.StartsAt.UTC()).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Ruang sudah dipesan pada waktu itu.")
	}

	row := &models.FacilityReservation{
		SchoolID:   schoolID,
		FacilityID: facility.ID,
		BookedBy:   in.BookedBy,
		Title:      title,
		Purpose:    purposePtr,
		StartsAt:   in.StartsAt.UTC(),
		EndsAt:     in.EndsAt.UTC(),
		Status:     models.ReservationScheduled,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CancelReservation cancels a scheduled booking.
func CancelReservation(ctx context.Context, id int64) (*models.FacilityReservation, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.FacilityReservation]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Reservasi tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != models.ReservationScheduled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Reservasi tidak dapat dibatalkan.")
	}

	if err := model.Update(ctx, &row, db.Values{"status": models.ReservationCancelled}); err != nil {
		return nil, err
	}

	return &row, nil
}

// FacilityReservations lists a room's bookings, optionally overlapping a
// range.
func FacilityReservations(ctx context.Context, facilityID int64, from, to time.Time) ([]models.FacilityReservation, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	facility, err := model.Query[models.Facility]().WhereEq("id", facilityID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Ruang tidak ditemukan.")
		}

		return nil, err
	}

	query := model.Query[models.FacilityReservation]().WhereEq("facility_id", facility.ID)
	if !from.IsZero() || !to.IsZero() {
		if from.IsZero() || to.IsZero() || !to.After(from) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Rentang waktu tidak valid.")
		}
		query = query.Where("starts_at", "<", to.UTC()).Where("ends_at", ">", from.UTC())
	}

	return query.OrderBy("starts_at").OrderBy("id").Get(ctx)
}
