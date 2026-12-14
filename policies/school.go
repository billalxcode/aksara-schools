package policies

import (
	"context"

	"go.laravel.com/auth"

	appmodels "app/models"
	"app/modules/academics"
	"app/modules/automation"
	"app/modules/communication"
	"app/modules/documents"
	"app/modules/finance"
	"app/modules/identity"
	"app/modules/learning"
	"app/modules/operations"
	"app/modules/people"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
	"app/modules/scheduling"
	"app/modules/wellbeing"
)

// UpdateSchool allows a member with the update permission to edit the profile
// of the school in their tenant context.
func UpdateSchool(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionSchoolUpdate, school)
}

// UpdateSettings allows a member with the settings permission to change the
// settings of the school in their tenant context.
func UpdateSettings(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionSettingsUpdate, school)
}

// UpdateBranding allows a member with the branding permission to change the
// branding of the school in their tenant context.
func UpdateBranding(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionBrandingUpdate, school)
}

// ManageDomains allows a member with the domain permission to manage the
// domains of the school in their tenant context.
func ManageDomains(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionDomainsManage, school)
}

// UpdateLocalization allows a member with the localization permission to
// change the locale and timezone of the school in their tenant context.
func UpdateLocalization(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionLocalizationUpdate, school)
}

// ViewAudit allows a member with the audit permission to read the school's
// audit log.
func ViewAudit(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionAuditView, school)
}

// ManageBackups allows a member with the backup permission to start and read
// the school's backups.
func ManageBackups(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(platform.PermissionBackupsManage, school)
}

// ManageAnnouncements allows a member with the announcement permission to
// create and publish the school's announcements.
func ManageAnnouncements(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(communication.PermissionAnnouncementsManage, school)
}

// ViewFile allows a member with the view permission to read the school's
// files.
func ViewFile(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(documents.PermissionFilesView, school)
}

// ManageFile allows a member with the manage permission to store and delete
// the school's files.
func ManageFile(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(documents.PermissionFilesManage, school)
}

// ManageCalendar allows a member with the calendar permission to manage the
// school's calendar events.
func ManageCalendar(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionCalendarManage, school)
}

// ManageIntegrations allows a member with the integration permission to
// read and change the school's integrations.
func ManageIntegrations(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionIntegrationsManage, school)
}

// ManageAutomation allows a member with the automation permission to manage
// the school's automation rules.
func ManageAutomation(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionRulesManage, school)
}

// ManageCustomFields allows a member with the custom field permission to
// manage the school's field definitions and values.
func ManageCustomFields(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionCustomFieldsManage, school)
}

// ManageTemplates allows a member with the template permission to manage the
// school's document templates and generate documents.
func ManageTemplates(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(documents.PermissionTemplatesManage, school)
}

// ManageSchoolStructure allows a member with the structure permission to
// manage the school's grades, tracks, and departments.
func ManageSchoolStructure(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionStructureManage, school)
}

// ManageAcademicYears allows a member with the period permission to manage
// the school's academic years and semesters.
func ManageAcademicYears(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionAcademicYearsManage, school)
}

// ManageCurriculum allows a member with the curriculum permission to manage
// the school's curriculum versions.
func ManageCurriculum(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionCurriculumManage, school)
}

// ManageSubjects allows a member with the subject permission to manage the
// school's subjects.
func ManageSubjects(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionSubjectsManage, school)
}

// ManageClasses allows a member with the class permission to manage the
// school's classes.
func ManageClasses(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(academics.PermissionClassesManage, school)
}

// ViewStudents allows a member with the view permission to read the school's
// students.
func ViewStudents(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionStudentsView, school)
}

// ManageStudents allows a member with the manage permission to change the
// school's students.
func ManageStudents(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionStudentsManage, school)
}

// ManageAdmissions allows a member with the admission permission to manage
// the school's admission periods and applications.
func ManageAdmissions(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionAdmissionsManage, school)
}

// ManageEnrollments allows a member with the enrollment permission to place,
// transfer, and withdraw students.
func ManageEnrollments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionEnrollmentsManage, school)
}

// ViewGuardians allows a member with the view permission to read the
// school's guardians.
func ViewGuardians(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionGuardiansView, school)
}

// ManageGuardians allows a member with the manage permission to change the
// school's guardians.
func ManageGuardians(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionGuardiansManage, school)
}

// ViewTeachers allows a member with the view permission to read the school's
// teachers.
func ViewTeachers(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionTeachersView, school)
}

// ManageTeachers allows a member with the manage permission to change the
// school's teachers.
func ManageTeachers(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionTeachersManage, school)
}

// ViewStaff allows a member with the view permission to read the school's
// staff.
func ViewStaff(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionStaffView, school)
}

// ManageStaff allows a member with the manage permission to change the
// school's staff.
func ManageStaff(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionStaffManage, school)
}

// ManageTeacherAssignments allows a member with the assignment permission to
// assign teachers to classes and subjects.
func ManageTeacherAssignments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionTeacherAssignmentsManage, school)
}

// ManageTimetable allows a member with the timetable permission to manage
// the school's periods and schedule.
func ManageTimetable(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(scheduling.PermissionTimetableManage, school)
}

// ManageSubstitutes allows a member with the substitute permission to cover
// schedule slots.
func ManageSubstitutes(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(scheduling.PermissionSubstitutesManage, school)
}

// ManageAttendance allows a member with the attendance permission to record
// student attendance.
func ManageAttendance(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(scheduling.PermissionAttendanceManage, school)
}

// ManageLeave allows a member with the leave permission to manage leave
// types and requests.
func ManageLeave(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(scheduling.PermissionLeaveManage, school)
}

// ManageAssignments allows a member with the assignment permission to manage
// the school's assignments.
func ManageAssignments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionAssignmentsManage, school)
}

// ManageLearning allows a member with the learning permission to manage the
// school's courses and lessons.
func ManageLearning(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionLearningManage, school)
}

// ManageAssessments allows a member with the assessment permission to manage
// the school's assessments and scores.
func ManageAssessments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionAssessmentsManage, school)
}

// ManageGrades allows a member with the grade permission to manage the
// school's final grades.
func ManageGrades(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionGradesManage, school)
}

// ManageReportCards allows a member with the report card permission to
// generate and publish the school's report cards.
func ManageReportCards(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionReportCardsManage, school)
}

// ManageTranscripts allows a member with the transcript permission to
// generate and publish the school's transcripts.
func ManageTranscripts(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionTranscriptsManage, school)
}

// ManagePromotions allows a member with the promotion permission to run
// promotion and graduation batches.
func ManagePromotions(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionPromotionsManage, school)
}

// ViewDiscipline allows a member with the view permission to read the
// school's discipline records.
func ViewDiscipline(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionDisciplineView, school)
}

// ManageDiscipline allows a member with the manage permission to record and
// resolve incidents.
func ManageDiscipline(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionDisciplineManage, school)
}

// ViewCounseling allows a member with the view permission to read the
// school's counseling records.
func ViewCounseling(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(wellbeing.PermissionCounselingView, school)
}

// ManageCounseling allows a member with the manage permission to change the
// school's counseling records.
func ManageCounseling(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(wellbeing.PermissionCounselingManage, school)
}

// ViewStudentHealth allows a member with the view permission to read
// student health records.
func ViewStudentHealth(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(wellbeing.PermissionHealthView, school)
}

// ManageStudentHealth allows a member with the manage permission to change
// student health records.
func ManageStudentHealth(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(wellbeing.PermissionHealthManage, school)
}

// ViewLibrary allows a member with the view permission to read the school's
// library.
func ViewLibrary(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionLibraryView, school)
}

// ManageLibrary allows a member with the manage permission to change the
// school's library.
func ManageLibrary(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionLibraryManage, school)
}

// ViewExtracurricular allows a member with the view permission to read the
// school's activities.
func ViewExtracurricular(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionExtracurricularView, school)
}

// ManageExtracurricular allows a member with the manage permission to change
// the school's activities and memberships.
func ManageExtracurricular(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionExtracurricularManage, school)
}

// ViewEvents allows a member with the view permission to read the school's
// events.
func ViewEvents(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(communication.PermissionEventsView, school)
}

// ManageEvents allows a member with the manage permission to change the
// school's events and registrations.
func ManageEvents(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(communication.PermissionEventsManage, school)
}

// ViewMeetings allows a member with the view permission to read the
// school's meetings.
func ViewMeetings(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(communication.PermissionMeetingsView, school)
}

// ManageMeetings allows a member with the manage permission to schedule and
// book meetings.
func ManageMeetings(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(communication.PermissionMeetingsManage, school)
}

// ViewCertificates allows a member with the view permission to read the
// school's certificates.
func ViewCertificates(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionCertificatesView, school)
}

// ManageCertificates allows a member with the manage permission to issue and
// revoke certificates.
func ManageCertificates(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(learning.PermissionCertificatesManage, school)
}

// ViewAlumni allows a member with the view permission to read the school's
// alumni.
func ViewAlumni(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionAlumniView, school)
}

// ManageAlumni allows a member with the manage permission to change the
// school's alumni.
func ManageAlumni(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(people.PermissionAlumniManage, school)
}

// ViewFacilities allows a member with the view permission to read the
// school's facilities.
func ViewFacilities(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionFacilitiesView, school)
}

// ManageFacilities allows a member with the manage permission to change the
// school's facilities and reservations.
func ManageFacilities(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionFacilitiesManage, school)
}

// ViewInventory allows a member with the view permission to read the
// school's inventory.
func ViewInventory(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionInventoryView, school)
}

// ManageInventory allows a member with the manage permission to change the
// school's inventory.
func ManageInventory(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionInventoryManage, school)
}

// ViewCanteen allows a member with the view permission to read the school's
// canteen data.
func ViewCanteen(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionCanteenView, school)
}

// ManageCanteen allows a member with the manage permission to change the
// school's canteen data.
func ManageCanteen(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionCanteenManage, school)
}

// ViewTransportation allows a member with the view permission to read the
// school's transport data.
func ViewTransportation(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionTransportationView, school)
}

// ManageTransportation allows a member with the manage permission to change
// the school's transport data.
func ManageTransportation(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionTransportationManage, school)
}

// ViewHostel allows a member with the view permission to read the school's
// hostel data.
func ViewHostel(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionHostelView, school)
}

// ManageHostel allows a member with the manage permission to change the
// school's hostel data.
func ManageHostel(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(operations.PermissionHostelManage, school)
}

// ViewInvoices allows a member with the view permission to read the
// school's student invoices.
func ViewInvoices(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionInvoicesView, school)
}

// ManageInvoices allows a member with the manage permission to change the
// school's student invoices.
func ManageInvoices(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionInvoicesManage, school)
}

// ViewPayments allows a member with the view permission to read the
// school's student payments.
func ViewPayments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionPaymentsView, school)
}

// ManagePayments allows a member with the manage permission to record the
// school's student payments.
func ManagePayments(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionPaymentsManage, school)
}

// ViewScholarships allows a member with the view permission to read the
// school's scholarship programs and awards.
func ViewScholarships(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionScholarshipsView, school)
}

// ManageScholarships allows a member with the manage permission to change
// them.
func ManageScholarships(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionScholarshipsManage, school)
}

// ViewPayroll allows a member with the view permission to read the
// school's payroll.
func ViewPayroll(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionPayrollView, school)
}

// ManagePayroll allows a member with the manage permission to change the
// school's payroll.
func ManagePayroll(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionPayrollManage, school)
}

// ViewExpenses allows a member with the view permission to read the
// school's expenses.
func ViewExpenses(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionExpensesView, school)
}

// ManageExpenses allows a member with the manage permission to change the
// school's expenses.
func ManageExpenses(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionExpensesManage, school)
}

// ViewAccounting allows a member with the view permission to read the
// school's journals.
func ViewAccounting(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionAccountingView, school)
}

// ManageAccounting allows a member with the manage permission to change the
// school's journals.
func ManageAccounting(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(finance.PermissionAccountingManage, school)
}

// ViewJobRuns allows a member with the view permission to read the school's
// job execution records.
func ViewJobRuns(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionJobRunsView, school)
}

// ViewDataMigration allows a member with the view permission to read the
// school's migration ledger.
func ViewDataMigration(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionDataMigrationView, school)
}

// ManageDataMigration allows a member with the manage permission to run
// migrations.
func ManageDataMigration(school *platformmodels.School) auth.Ability[appmodels.User] {
	return schoolAbility(automation.PermissionDataMigrationManage, school)
}

// schoolAbility requires permission and that school is the tenant of ctx.
func schoolAbility(permission string, school *platformmodels.School) auth.Ability[appmodels.User] {
	return func(ctx context.Context, _ *appmodels.User) error {
		if err := identity.Authorize(ctx, permission); err != nil {
			return err
		}

		current, ok := platform.SchoolFrom(ctx)
		if !ok || current.ID != school.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
