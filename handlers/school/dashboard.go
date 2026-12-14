package school

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	academicsmodels "app/modules/academics/models"
	communicationmodels "app/modules/communication/models"
	financemodels "app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
	schedmodels "app/modules/scheduling/models"
)

var weekdayNames = [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
var monthShort = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Dashboard renders the school admin home with real aggregates.
func Dashboard(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	now := time.Now()
	day := int(now.Weekday())
	if day == 0 {
		day = 7
	}

	studentCount, err := model.Query[peoplemodels.Student]().
		WhereEq("school_id", school.ID).
		WhereEq("status", peoplemodels.StudentStatusActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	teacherCount, err := model.Query[peoplemodels.Teacher]().
		WhereEq("school_id", school.ID).
		WhereEq("employment_status", peoplemodels.EmploymentStatusActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	classCount, err := model.Query[academicsmodels.Class]().
		WhereEq("school_id", school.ID).
		WhereEq("status", academicsmodels.StructureStatusActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	issuedInvoices := model.Query[financemodels.StudentInvoice]().
		WhereEq("school_id", school.ID).
		WhereEq("status", financemodels.InvoiceStatusIssued)
	totalBilled, err := issuedInvoices.Sum[numeric.Decimal](r, "total")
	if err != nil {
		return web.Fail(err)
	}
	totalPaid, err := issuedInvoices.Sum[numeric.Decimal](r, "paid_amount")
	if err != nil {
		return web.Fail(err)
	}
	outstanding := totalBilled.Sub(totalPaid)

	todaySchedule, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", school.ID).
		WhereEq("day_of_week", day).
		With("class", "subject", "period").
		OrderBy("period_id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	teacherIDs := make([]int64, 0, len(todaySchedule))
	for _, entry := range todaySchedule {
		teacherIDs = append(teacherIDs, entry.TeacherID)
	}
	teacherNames := map[int64]string{}
	if len(teacherIDs) > 0 {
		teachers, err := model.Query[peoplemodels.Teacher]().WhereIn("id", teacherIDs).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, teacher := range teachers {
			teacherNames[teacher.ID] = teacher.Name
		}
	}

	schedule := make([]inertia.Props, 0, len(todaySchedule))
	for _, entry := range todaySchedule {
		item := inertia.Props{"teacher": teacherNames[entry.TeacherID]}
		if entry.Class != nil {
			item["class"] = entry.Class.DisplayName
		}
		if entry.Subject != nil {
			item["subject"] = entry.Subject.Name
		}
		if entry.Period != nil {
			item["period"] = entry.Period.Name
			item["startsAtMinute"] = entry.Period.StartsAtMinute
			item["endsAtMinute"] = entry.Period.EndsAtMinute
		}
		schedule = append(schedule, item)
	}

	attendanceRecords, err := model.Query[schedmodels.AttendanceRecord]().
		WhereEq("school_id", school.ID).
		WhereEq("date", date.Of(now)).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	attendanceCounts := map[schedmodels.AttendanceStatus]int{}
	for _, record := range attendanceRecords {
		attendanceCounts[record.Status]++
	}
	attendance := inertia.Props{
		"present":    attendanceCounts[schedmodels.AttendancePresent],
		"absent":     attendanceCounts[schedmodels.AttendanceAbsent],
		"late":       attendanceCounts[schedmodels.AttendanceLate],
		"sick":       attendanceCounts[schedmodels.AttendanceSick],
		"permission": attendanceCounts[schedmodels.AttendancePermission],
	}

	announcementRows, err := model.Query[communicationmodels.Announcement]().
		WhereEq("school_id", school.ID).
		WhereEq("status", communicationmodels.AnnouncementStatusPublished).
		OrderByDesc("published_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	announcements := make([]inertia.Props, 0, len(announcementRows))
	for _, announcement := range announcementRows {
		item := inertia.Props{"title": announcement.Title}
		if announcement.PublishedAt != nil {
			item["publishedAt"] = announcement.PublishedAt.Format(time.RFC3339)
		}
		announcements = append(announcements, item)
	}

	auditRows, err := model.Query[platformmodels.AuditLog]().
		WhereEq("school_id", school.ID).
		OrderByDesc("id").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	activity := make([]inertia.Props, 0, len(auditRows))
	for _, entry := range auditRows {
		activity = append(activity, inertia.Props{
			"action":    entry.Action,
			"actorType": entry.ActorType,
			"createdAt": entry.CreatedAt.Format(time.RFC3339),
		})
	}

	dueRows, err := model.Query[financemodels.StudentInvoice]().
		WhereEq("school_id", school.ID).
		WhereEq("status", financemodels.InvoiceStatusIssued).
		With("student").
		OrderBy("due_on").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	dueInvoices := make([]inertia.Props, 0, len(dueRows))
	for _, invoice := range dueRows {
		item := inertia.Props{
			"id":      invoice.ID,
			"total":   invoice.Total.String(),
			"dueOn":   invoice.DueOn.String(),
			"balance": invoice.Total.Sub(invoice.PaidAmount).String(),
		}
		if invoice.Number != nil {
			item["number"] = *invoice.Number
		}
		if invoice.Student != nil {
			item["student"] = invoice.Student.Name
		}
		dueInvoices = append(dueInvoices, item)
	}

	trendStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -5, 0)
	recentStudents, err := model.Query[peoplemodels.Student]().
		WhereEq("school_id", school.ID).
		Where("created_at", ">=", trendStart).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	perMonth := map[string]int{}
	for _, student := range recentStudents {
		perMonth[student.CreatedAt.UTC().Format("2006-01")]++
	}
	trendLabels := make([]string, 0, 6)
	trendValues := make([]int, 0, 6)
	for i := 0; i < 6; i++ {
		month := trendStart.AddDate(0, i, 0)
		trendLabels = append(trendLabels, monthShort[month.Month()-1])
		trendValues = append(trendValues, perMonth[month.Format("2006-01")])
	}

	user := models.CurrentUser(r)
	userName := ""
	if user != nil {
		userName = user.Name
	}

	return inertia.Render("School/Admin/Dashboard", inertia.Props{
		"today": inertia.Props{
			"label": fmt.Sprintf("%s, %d %s %d", weekdayNames[day-1], now.Day(), monthNames[now.Month()-1], now.Year()),
			"iso":   now.Format("2006-01-02"),
		},
		"user": inertia.Props{"name": userName},
		"stats": inertia.Props{
			"students":    studentCount,
			"teachers":    teacherCount,
			"classes":     classCount,
			"outstanding": outstanding.String(),
		},
		"trend":         inertia.Props{"labels": trendLabels, "values": trendValues},
		"schedule":      schedule,
		"attendance":    attendance,
		"announcements": announcements,
		"activity":      activity,
		"dueInvoices":   dueInvoices,
	})
}
