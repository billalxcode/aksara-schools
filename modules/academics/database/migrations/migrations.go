package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001600_academics_create_calendar_events_table", Run: createCalendarEventsTable},
	{Name: "2026_12_13_002400_academics_create_grade_levels_table", Run: createGradeLevelsTable},
	{Name: "2026_12_13_002410_academics_create_tracks_table", Run: createTracksTable},
	{Name: "2026_12_13_002420_academics_create_departments_table", Run: createDepartmentsTable},
	{Name: "2026_12_13_002500_academics_create_academic_years_table", Run: createAcademicYearsTable},
	{Name: "2026_12_13_002510_academics_create_terms_table", Run: createTermsTable},
	{Name: "2026_12_13_002600_academics_create_curricula_table", Run: createCurriculaTable},
	{Name: "2026_12_13_002700_academics_create_subjects_table", Run: createSubjectsTable},
	{Name: "2026_12_13_002710_academics_create_subject_grades_table", Run: createSubjectGradesTable},
	{Name: "2026_12_13_002800_academics_create_classes_table", Run: createClassesTable},
}
