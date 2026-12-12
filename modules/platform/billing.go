package platform

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

var planCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// PlanInput describes a SaaS plan.
type PlanInput struct {
	Code            string
	Name            string
	PricePerStudent numeric.Decimal
	PricePerTeacher numeric.Decimal
	PricePerStaff   numeric.Decimal
	Currency        string
	BillingPeriod   models.BillingPeriod
	IsCustom        bool
}

// CreatePlan stores a plan. The code is unique and the currency is stored in
// uppercase.
func CreatePlan(ctx context.Context, in PlanInput) (*models.Plan, error) {
	code := strings.ToLower(strings.TrimSpace(in.Code))
	if len(code) > 40 || !planCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode plan tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama plan wajib diisi maksimal 100 karakter.")
	}

	for _, price := range []numeric.Decimal{in.PricePerStudent, in.PricePerTeacher, in.PricePerStaff} {
		if price.Sign() < 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Harga plan tidak boleh negatif.")
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = "IDR"
	}
	if !currencyPattern.MatchString(currency) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Mata uang harus 3 huruf.")
	}

	period := in.BillingPeriod
	if period == "" {
		period = models.BillingPeriodMonthly
	}
	if !period.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Periode tagihan tidak valid.")
	}

	plan := &models.Plan{
		Code:            code,
		Name:            name,
		PricePerStudent: in.PricePerStudent,
		PricePerTeacher: in.PricePerTeacher,
		PricePerStaff:   in.PricePerStaff,
		Currency:        currency,
		BillingPeriod:   period,
		IsCustom:        in.IsCustom,
		Status:          models.PlanStatusActive,
	}
	if err := model.Create(ctx, plan); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode plan sudah dipakai.")
		}

		return nil, err
	}

	return plan, nil
}

// PriceSubscription totals a plan for the given seat counts.
func PriceSubscription(plan *models.Plan, students, teachers, staff int) (numeric.Decimal, error) {
	if plan == nil {
		return numeric.Decimal{}, web.Errorf(http.StatusNotFound, "Plan tidak ditemukan.")
	}
	if students < 0 || teachers < 0 || staff < 0 {
		return numeric.Decimal{}, web.Errorf(http.StatusUnprocessableEntity, "Jumlah pengguna tidak boleh negatif.")
	}

	total := plan.PricePerStudent.Mul(numeric.FromInt(int64(students))).
		Add(plan.PricePerTeacher.Mul(numeric.FromInt(int64(teachers)))).
		Add(plan.PricePerStaff.Mul(numeric.FromInt(int64(staff))))

	return total, nil
}

// SubscribeInput describes a school's subscription.
type SubscribeInput struct {
	SchoolID   int64
	PlanID     int64
	ContractNo string
	Students   int
	Teachers   int
	Staff      int
	StartsAt   time.Time
}

// SubscribeSchool records a school's subscription with a frozen price
// snapshot. A school may have only one active subscription.
func SubscribeSchool(ctx context.Context, in SubscribeInput) (*models.SchoolSubscription, error) {
	school, err := model.Query[models.School]().WhereEq("id", in.SchoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Sekolah tidak ditemukan.")
		}

		return nil, err
	}

	plan, err := model.Query[models.Plan]().WhereEq("id", in.PlanID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Plan tidak ditemukan.")
		}

		return nil, err
	}
	if plan.Status != models.PlanStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Plan tidak aktif.")
	}

	total, err := PriceSubscription(&plan, in.Students, in.Teachers, in.Staff)
	if err != nil {
		return nil, err
	}

	active, err := model.Query[models.SchoolSubscription]().
		WhereEq("school_id", school.ID).
		WhereEq("status", models.SubscriptionStatusActive).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sekolah sudah memiliki langganan aktif.")
	}

	startsAt := in.StartsAt.UTC()
	if in.StartsAt.IsZero() {
		startsAt = date.Now(ctx).UTC()
	}

	var contractNo *string
	if value := strings.TrimSpace(in.ContractNo); value != "" {
		contractNo = &value
	}

	subscription := &models.SchoolSubscription{
		SchoolID:   school.ID,
		PlanID:     plan.ID,
		ContractNo: contractNo,
		Status:     models.SubscriptionStatusActive,
		StartsAt:   startsAt,
		PriceSnapshot: db.NewJSON(models.BillingSnapshot{
			PlanCode:        plan.Code,
			Currency:        plan.Currency,
			BillingPeriod:   plan.BillingPeriod,
			Students:        in.Students,
			Teachers:        in.Teachers,
			Staff:           in.Staff,
			PricePerStudent: plan.PricePerStudent,
			PricePerTeacher: plan.PricePerTeacher,
			PricePerStaff:   plan.PricePerStaff,
			Total:           total,
		}),
	}
	if err := model.Create(ctx, subscription); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nomor kontrak sudah dipakai.")
		}

		return nil, err
	}

	return subscription, nil
}

// CancelSubscription ends an active subscription at endsAt.
func CancelSubscription(ctx context.Context, subscription *models.SchoolSubscription, endsAt time.Time) error {
	if subscription == nil {
		return web.Errorf(http.StatusNotFound, "Langganan tidak ditemukan.")
	}
	if subscription.Status != models.SubscriptionStatusActive {
		return web.Errorf(http.StatusUnprocessableEntity, "Langganan tidak aktif.")
	}

	ends := endsAt.UTC()
	if endsAt.IsZero() || ends.Before(subscription.StartsAt) {
		return web.Errorf(http.StatusUnprocessableEntity, "Tanggal berakhir tidak valid.")
	}

	return model.Update(ctx, subscription, db.Values{
		"status":  models.SubscriptionStatusCancelled,
		"ends_at": ends,
	})
}
