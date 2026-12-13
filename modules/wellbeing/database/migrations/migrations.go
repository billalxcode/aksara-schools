package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_004900_wellbeing_create_counseling_cases_table", Run: createCounselingCasesTable},
	{Name: "2026_12_14_004910_wellbeing_create_counseling_sessions_table", Run: createCounselingSessionsTable},
}
