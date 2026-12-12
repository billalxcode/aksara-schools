package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/identity/models"
)

// builtInRole is one protected role every school can use.
type builtInRole struct {
	Key  string
	Name string
}

// builtInRoles are the school-level roles from the v1 decisions. The platform
// admin role is not a school role and is not seeded here.
var builtInRoles = []builtInRole{
	{Key: "school_admin", Name: "Admin Sekolah"},
	{Key: "teacher", Name: "Guru"},
	{Key: "staff", Name: "Staff"},
	{Key: "student", Name: "Siswa"},
	{Key: "parent", Name: "Orang Tua"},
	{Key: "principal", Name: "Kepala Sekolah"},
	{Key: "registrar", Name: "Registrar"},
	{Key: "finance", Name: "Keuangan"},
	{Key: "homeroom_teacher", Name: "Wali Kelas"},
	{Key: "subject_teacher", Name: "Guru Mata Pelajaran"},
	{Key: "librarian", Name: "Pustakawan"},
}

func rolesSeeder(ctx context.Context) error {
	for _, entry := range builtInRoles {
		existing, err := model.Query[models.Role]().
			WhereEq("key", entry.Key).
			WhereNull("school_id").
			First(ctx)
		if err != nil {
			if !db.IsNotFound(err) {
				return err
			}

			role := models.Role{
				Key:      entry.Key,
				Name:     entry.Name,
				Type:     models.RoleTypeBuiltIn,
				IsLocked: true,
			}
			if err := model.Create(ctx, &role); err != nil {
				return err
			}

			continue
		}

		if existing.Name == entry.Name && existing.Type == models.RoleTypeBuiltIn && existing.IsLocked {
			continue
		}

		if err := model.Update(ctx, &existing, db.Values{
			"name":      entry.Name,
			"type":      models.RoleTypeBuiltIn,
			"is_locked": true,
		}); err != nil {
			return err
		}
	}

	return nil
}
