package factories

import (
	"go.laravel.com/factory"

	"app/modules/platform/models"
)

// BackupRun makes a completed tenant backup for a new school.
var BackupRun = factory.New(func(fake *factory.Faker) models.BackupRun {
	started := fake.Now()
	finished := started.Add(2)
	size := int64(1024)

	return models.BackupRun{
		Type:        models.BackupTypeTenant,
		StoragePath: new("backups/test.dump"),
		Status:      models.BackupStatusCompleted,
		StartedAt:   &started,
		FinishedAt:  &finished,
		SizeBytes:   &size,
	}
}).For("school", School)
