package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/school"
	"app/handlers/teacher"
	"app/handlers/welcome"
	"app/modules/identity"
	"app/modules/platform"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	schoolRoutes := route.Name("school.").Middleware(
		platform.RequireTenant{},
		auth.Authenticate{},
		auth.RequireVerifiedEmail{},
		identity.RequireMembership{},
		identity.ShareAccess{},
		platform.ShareTenant{},
	)

	schoolRoutes.Get("/school", school.Dashboard).Name("dashboard")
	schoolRoutes.Get("/school/students", school.Students).Name("students.index")
	schoolRoutes.Post("/school/students", school.StoreStudent).Name("students.store")
	schoolRoutes.Get("/school/students/{student}", school.ShowStudent).Name("students.show")
	schoolRoutes.Put("/school/students/{student}", school.UpdateStudent).Name("students.update")
	schoolRoutes.Post("/school/students/{student}/archive", school.ArchiveStudent).Name("students.archive")

	schoolRoutes.Get("/school/teachers", school.Teachers).Name("teachers.index")
	schoolRoutes.Post("/school/teachers", school.StoreTeacher).Name("teachers.store")
	schoolRoutes.Put("/school/teachers/{teacher}", school.UpdateTeacher).Name("teachers.update")
	schoolRoutes.Post("/school/teachers/{teacher}/archive", school.ArchiveTeacher).Name("teachers.archive")

	schoolRoutes.Get("/school/staff", school.StaffList).Name("staff.index")
	schoolRoutes.Post("/school/staff", school.StoreStaff).Name("staff.store")
	schoolRoutes.Put("/school/staff/{staff}", school.UpdateStaff).Name("staff.update")
	schoolRoutes.Post("/school/staff/{staff}/archive", school.ArchiveStaff).Name("staff.archive")

	schoolRoutes.Get("/school/classes", school.Classes).Name("classes.index")
	schoolRoutes.Post("/school/classes", school.StoreClass).Name("classes.store")
	schoolRoutes.Get("/school/classes/{class}", school.ShowClass).Name("classes.show")

	schoolRoutes.Get("/school/subjects", school.Subjects).Name("subjects.index")
	schoolRoutes.Post("/school/subjects", school.StoreSubject).Name("subjects.store")

	schoolRoutes.Get("/school/schedule", school.Schedule).Name("schedule.index")
	schoolRoutes.Post("/school/schedule", school.StoreSchedule).Name("schedule.store")
	schoolRoutes.Post("/school/schedule/{schedule}/destroy", school.DestroySchedule).Name("schedule.destroy")

	schoolRoutes.Get("/school/assessments", school.Assessments).Name("assessments.index")
	schoolRoutes.Post("/school/assessments", school.StoreAssessment).Name("assessments.store")
	schoolRoutes.Post("/school/assessments/{assessment}/publish", school.PublishAssessment).Name("assessments.publish")
	schoolRoutes.Post("/school/assessments/{assessment}/scores", school.SaveScores).Name("assessments.scores")

	schoolRoutes.Get("/school/report-cards", school.ReportCards).Name("report_cards.index")
	schoolRoutes.Post("/school/report-cards/generate", school.GenerateReportCard).Name("report_cards.generate")
	schoolRoutes.Post("/school/report-cards/generate-all", school.GenerateAllReportCards).Name("report_cards.generate_all")
	schoolRoutes.Get("/school/report-cards/{report_card}", school.ShowReportCard).Name("report_cards.show")
	schoolRoutes.Post("/school/report-cards/{report_card}/publish", school.PublishReportCard).Name("report_cards.publish")

	schoolRoutes.Get("/school/transcripts", school.Transcripts).Name("transcripts.index")
	schoolRoutes.Post("/school/transcripts/generate", school.GenerateTranscript).Name("transcripts.generate")
	schoolRoutes.Post("/school/transcripts/{transcript}/publish", school.PublishTranscript).Name("transcripts.publish")

	schoolRoutes.Get("/school/invoices", school.Invoices).Name("invoices.index")
	schoolRoutes.Post("/school/invoices", school.StoreInvoice).Name("invoices.store")
	schoolRoutes.Get("/school/invoices/{invoice}", school.ShowInvoice).Name("invoices.show")
	schoolRoutes.Post("/school/invoices/{invoice}/issue", school.IssueInvoice).Name("invoices.issue")
	schoolRoutes.Post("/school/invoices/{invoice}/cancel", school.CancelInvoice).Name("invoices.cancel")
	schoolRoutes.Post("/school/invoices/{invoice}/payments", school.RecordInvoicePayment).Name("invoices.payments")
	schoolRoutes.Get("/school/payments", school.Payments).Name("payments.index")

	schoolRoutes.Get("/school/scholarships", school.Scholarships).Name("scholarships.index")
	schoolRoutes.Post("/school/scholarships/programs", school.StoreScholarshipProgram).Name("scholarships.programs.store")
	schoolRoutes.Post("/school/scholarships/awards", school.StoreScholarshipAward).Name("scholarships.awards.store")
	schoolRoutes.Post("/school/scholarships/awards/{award}/end", school.EndScholarshipAward).Name("scholarships.awards.end")

	schoolRoutes.Get("/school/payroll", school.Payroll).Name("payroll.index")
	schoolRoutes.Post("/school/payroll", school.StorePayrollRun).Name("payroll.store")
	schoolRoutes.Post("/school/payroll/{run}/items", school.StorePayrollItem).Name("payroll.items.store")
	schoolRoutes.Post("/school/payroll/{run}/process", school.ProcessPayroll).Name("payroll.process")
	schoolRoutes.Post("/school/payroll/{run}/pay", school.PayPayroll).Name("payroll.pay")

	schoolRoutes.Get("/school/expenses", school.ExpensesPage).Name("expenses.index")
	schoolRoutes.Post("/school/expenses/vendors", school.StoreVendor).Name("expenses.vendors.store")
	schoolRoutes.Post("/school/expenses", school.StoreExpense).Name("expenses.store")
	schoolRoutes.Post("/school/expenses/{expense}/approve", school.ApproveExpense).Name("expenses.approve")
	schoolRoutes.Post("/school/expenses/{expense}/pay", school.PayExpense).Name("expenses.pay")
	schoolRoutes.Post("/school/expenses/{expense}/cancel", school.CancelExpense).Name("expenses.cancel")

	schoolRoutes.Get("/school/accounting", school.AccountingPage).Name("accounting.index")
	schoolRoutes.Post("/school/accounting/accounts", school.StoreAccount).Name("accounting.accounts.store")
	schoolRoutes.Post("/school/accounting/journals", school.StoreJournal).Name("accounting.journals.store")
	schoolRoutes.Post("/school/accounting/journals/{journal}/post", school.PostJournal).Name("accounting.journals.post")

	schoolRoutes.Get("/school/announcements", school.Announcements).Name("announcements.index")
	schoolRoutes.Post("/school/announcements", school.StoreAnnouncement).Name("announcements.store")
	schoolRoutes.Post("/school/announcements/{announcement}/publish", school.PublishAnnouncement).Name("announcements.publish")

	schoolRoutes.Get("/school/messages", school.MessagesPage).Name("messages.index")
	schoolRoutes.Post("/school/messages", school.StoreConversation).Name("messages.store")
	schoolRoutes.Post("/school/messages/{conversation}/send", school.SendMessage).Name("messages.send")

	schoolRoutes.Get("/school/events", school.EventsPage).Name("events.index")
	schoolRoutes.Post("/school/events", school.StoreEvent).Name("events.store")
	schoolRoutes.Post("/school/events/{event}/publish", school.PublishEvent).Name("events.publish")
	schoolRoutes.Post("/school/events/{event}/registrations", school.StoreEventRegistration).Name("events.registrations.store")
	schoolRoutes.Post("/school/events/registrations/{registration}/cancel", school.CancelEventRegistration).Name("events.registrations.cancel")
	schoolRoutes.Post("/school/events/registrations/{registration}/attend", school.AttendEventRegistration).Name("events.registrations.attend")

	schoolRoutes.Get("/school/meetings", school.MeetingsPage).Name("meetings.index")
	schoolRoutes.Post("/school/meetings", school.StoreMeetingSlot).Name("meetings.store")
	schoolRoutes.Post("/school/meetings/{meeting}/book", school.BookMeeting).Name("meetings.book")
	schoolRoutes.Post("/school/meetings/{meeting}/cancel", school.CancelMeeting).Name("meetings.cancel")
	schoolRoutes.Post("/school/meetings/{meeting}/complete", school.CompleteMeeting).Name("meetings.complete")

	schoolRoutes.Get("/school/settings", school.Settings).Name("settings.index")
	schoolRoutes.Put("/school/settings/profile", school.UpdateSettingsProfile).Name("settings.profile")
	schoolRoutes.Put("/school/settings/branding", school.UpdateSettingsBranding).Name("settings.branding")
	schoolRoutes.Post("/school/settings/modules/{module}/toggle", school.ToggleModule).Name("settings.modules.toggle")

	schoolRoutes.Get("/school/reports", school.ReportsPage).Name("reports.index")
	schoolRoutes.Get("/school/reports/export", school.ExportReport).Name("reports.export")

	teacherRoutes := route.Name("teacher.").Middleware(
		platform.RequireTenant{},
		auth.Authenticate{},
		auth.RequireVerifiedEmail{},
		identity.RequireMembership{},
		identity.ShareAccess{},
		platform.ShareTenant{},
	)
	teacherRoutes.Get("/teacher", teacher.Dashboard).Name("dashboard")
	teacherRoutes.Get("/teacher/classes", teacher.Classes).Name("classes.index")
	teacherRoutes.Get("/teacher/attendance", teacher.AttendancePage).Name("attendance.index")
	teacherRoutes.Post("/teacher/attendance", teacher.SaveAttendance).Name("attendance.store")
	teacherRoutes.Get("/teacher/assignments", teacher.AssignmentsPage).Name("assignments.index")
	teacherRoutes.Post("/teacher/assignments", teacher.StoreAssignment).Name("assignments.store")
	teacherRoutes.Post("/teacher/assignments/{assignment}/publish", teacher.PublishAssignment).Name("assignments.publish")
	teacherRoutes.Post("/teacher/assignments/{assignment}/submissions/{submission}/grade", teacher.GradeSubmission).Name("assignments.grade")
	teacherRoutes.Get("/teacher/assessments", teacher.AssessmentsPage).Name("assessments.index")
	teacherRoutes.Post("/teacher/assessments", teacher.StoreAssessment).Name("assessments.store")
	teacherRoutes.Post("/teacher/assessments/{assessment}/publish", teacher.PublishAssessment).Name("assessments.publish")
	teacherRoutes.Post("/teacher/assessments/{assessment}/scores", teacher.SaveAssessmentScores).Name("assessments.scores")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
