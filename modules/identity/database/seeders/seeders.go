package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "identity:permissions", Run: permissionsSeeder},
	{Name: "identity:roles", Run: rolesSeeder},
}
