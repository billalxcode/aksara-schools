package learning

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/learning/database/migrations"
	"app/modules/learning/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "learning",
		Name:              "Pembelajaran dan Penilaian",
		Description:       "Tugas, LMS, ujian, gradebook, rapor, transkrip, promosi, dan sertifikat.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "people", "scheduling", "documents"},
		RouteNamePrefix:   "learning.",
		FrontendNamespace: "learning",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionAssignmentsManage, PermissionLearningManage, PermissionAssessmentsManage, PermissionGradesManage, PermissionReportCardsManage, PermissionTranscriptsManage, PermissionCertificatesView, PermissionCertificatesManage},
		Tables:            []string{"assignments", "assignment_submissions", "learning_courses", "learning_lessons", "learning_progress", "assessment_categories", "assessments", "assessment_scores", "grade_entries", "report_cards", "report_card_lines", "transcripts", "transcript_lines", "certificate_types", "certificates"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
