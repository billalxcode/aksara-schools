package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/identity/models"
	"app/modules/identity/permissions"
)

func permissionsSeeder(ctx context.Context) error {
	for _, entry := range permissions.All {
		existing, err := model.Query[models.Permission]().WhereEq("key", entry.Key).First(ctx)
		if err != nil {
			if !db.IsNotFound(err) {
				return err
			}

			permission := models.Permission{Key: entry.Key, Area: entry.Area, Description: entry.Description}
			if err := model.Create(ctx, &permission); err != nil {
				return err
			}

			continue
		}

		if existing.Area == entry.Area && existing.Description == entry.Description {
			continue
		}

		if err := model.Update(ctx, &existing, db.Values{
			"area":        entry.Area,
			"description": entry.Description,
		}); err != nil {
			return err
		}
	}

	return nil
}
