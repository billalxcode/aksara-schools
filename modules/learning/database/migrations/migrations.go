package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_005500_learning_create_certificate_types_table", Run: createCertificateTypesTable},
	{Name: "2026_12_14_005510_learning_create_certificates_table", Run: createCertificatesTable},
	{Name: "2026_12_14_004100_learning_create_assignments_table", Run: createAssignmentsTable},
	{Name: "2026_12_14_004110_learning_create_assignment_submissions_table", Run: createAssignmentSubmissionsTable},
	{Name: "2026_12_14_004200_learning_create_learning_courses_table", Run: createLearningCoursesTable},
	{Name: "2026_12_14_004210_learning_create_learning_lessons_table", Run: createLearningLessonsTable},
	{Name: "2026_12_14_004220_learning_create_learning_progress_table", Run: createLearningProgressTable},
	{Name: "2026_12_14_004300_learning_create_assessment_categories_table", Run: createAssessmentCategoriesTable},
	{Name: "2026_12_14_004310_learning_create_assessments_table", Run: createAssessmentsTable},
	{Name: "2026_12_14_004320_learning_create_assessment_scores_table", Run: createAssessmentScoresTable},
	{Name: "2026_12_14_004400_learning_create_grade_entries_table", Run: createGradeEntriesTable},
	{Name: "2026_12_14_004500_learning_create_report_cards_table", Run: createReportCardsTable},
	{Name: "2026_12_14_004510_learning_create_report_card_lines_table", Run: createReportCardLinesTable},
	{Name: "2026_12_14_004600_learning_create_transcripts_table", Run: createTranscriptsTable},
	{Name: "2026_12_14_004610_learning_create_transcript_lines_table", Run: createTranscriptLinesTable},
}
