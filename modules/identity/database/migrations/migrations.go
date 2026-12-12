package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_12_000120_create_school_memberships_table", Run: createSchoolMembershipsTable},
}
