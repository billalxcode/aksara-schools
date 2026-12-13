package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_004100_learning_create_assignments_table", Run: createAssignmentsTable},
	{Name: "2026_12_14_004110_learning_create_assignment_submissions_table", Run: createAssignmentSubmissionsTable},
}
