package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_004900_wellbeing_create_counseling_cases_table", Run: createCounselingCasesTable},
	{Name: "2026_12_14_004910_wellbeing_create_counseling_sessions_table", Run: createCounselingSessionsTable},
	{Name: "2026_12_14_005000_wellbeing_create_student_health_notes_table", Run: createStudentHealthNotesTable},
	{Name: "2026_12_14_005010_wellbeing_create_student_health_visits_table", Run: createStudentHealthVisitsTable},
}
