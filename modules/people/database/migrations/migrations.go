package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_002900_people_create_students_table", Run: createStudentsTable},
	{Name: "2026_12_13_003000_people_create_admission_periods_table", Run: createAdmissionPeriodsTable},
	{Name: "2026_12_13_003010_people_create_admission_applications_table", Run: createAdmissionApplicationsTable},
	{Name: "2026_12_13_003100_people_create_enrollments_table", Run: createEnrollmentsTable},
	{Name: "2026_12_13_003200_people_create_guardians_table", Run: createGuardiansTable},
	{Name: "2026_12_13_003210_people_create_student_guardians_table", Run: createStudentGuardiansTable},
	{Name: "2026_12_13_003300_people_create_teachers_table", Run: createTeachersTable},
	{Name: "2026_12_13_003400_people_create_staff_table", Run: createStaffTable},
	{Name: "2026_12_14_004700_people_create_promotion_batches_table", Run: createPromotionBatchesTable},
	{Name: "2026_12_14_004710_people_create_promotion_decisions_table", Run: createPromotionDecisionsTable},
	{Name: "2026_12_14_004800_people_create_discipline_categories_table", Run: createDisciplineCategoriesTable},
	{Name: "2026_12_14_004810_people_create_discipline_incidents_table", Run: createDisciplineIncidentsTable},
	{Name: "2026_12_14_005600_people_create_alumni_table", Run: createAlumniTable},
	{Name: "2026_12_13_003500_people_create_teacher_assignments_table", Run: createTeacherAssignmentsTable},
}
