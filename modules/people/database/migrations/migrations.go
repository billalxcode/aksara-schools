package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_002900_people_create_students_table", Run: createStudentsTable},
}
