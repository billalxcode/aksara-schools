package people_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreatePromotionBatch(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, _, _ := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}
	if batch.Status != peoplemodels.PromotionBatchDraft {
		t.Fatalf("status = %q, want draft", batch.Status)
	}

	batches, err := people.PromotionBatches(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 1 {
		t.Fatalf("batches = %d, want 1", len(batches))
	}
}

func TestBatchValidatesYears(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, _, _ := promotionFixtures(t, ctx)

	if _, err := people.CreatePromotionBatch(ctx, from.ID, &from.ID); !isStatus(err, 422) {
		t.Fatalf("same year error = %v, want 422", err)
	}
	if _, err := people.CreatePromotionBatch(ctx, to.ID, &from.ID); !isStatus(err, 422) {
		t.Fatalf("earlier target error = %v, want 422", err)
	}
}

func TestDecisionRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, toClass, _ := promotionFixtures(t, ctx)
	outsider := studentAt(t, ctx, "2026999")

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, outsider.ID, peoplemodels.PromotionDecisionPromote, &toClass.ID, ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestGraduateRejectsClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, toClass, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionGraduate, &toClass.ID, ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPromoteRequiresClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, _, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, nil, ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestToClassMustBeInTargetYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, fromClass, _, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, &fromClass.ID, ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestBatchWithoutTargetYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, _, _, _, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, nil, ""); !isStatus(err, 422) {
		t.Fatalf("promote error = %v, want 422", err)
	}
	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionGraduate, nil, ""); err != nil {
		t.Fatalf("graduate without target year = %v, want it allowed", err)
	}
}

func TestDuplicateDecision(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, toClass, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, &toClass.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionRetain, &toClass.ID, ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestFinalizePromotes(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, fromClass, toClass, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}
	decision, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, &toClass.ID, "")
	if err != nil {
		t.Fatal(err)
	}

	finalized, err := people.FinalizePromotionBatch(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if finalized.Status != peoplemodels.PromotionBatchFinalized {
		t.Fatalf("status = %q, want finalized", finalized.Status)
	}

	old, err := model.Query[peoplemodels.Enrollment]().WhereEq("student_id", student.ID).WhereEq("class_id", fromClass.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if old.EndedOn == nil || old.Status != peoplemodels.EnrollmentStatusCompleted {
		t.Fatalf("old enrollment = %+v, want it ended and completed", old)
	}

	next, err := model.Query[peoplemodels.Enrollment]().WhereEq("student_id", student.ID).WhereEq("class_id", toClass.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if next.AcademicYearID != to.ID || next.EndedOn != nil {
		t.Fatalf("next enrollment = %+v, want an active row in the target year", next)
	}

	stored, err := model.Query[peoplemodels.PromotionDecision]().WhereEq("id", decision.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AppliedAt == nil {
		t.Fatal("applied_at is empty")
	}
}

func TestFinalizeGraduates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, fromClass, _, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionGraduate, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := people.FinalizePromotionBatch(ctx, batch.ID); err != nil {
		t.Fatal(err)
	}

	stored, err := people.Student(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != peoplemodels.StudentStatusGraduated {
		t.Fatalf("status = %q, want graduated", stored.Status)
	}

	old, err := model.Query[peoplemodels.Enrollment]().WhereEq("student_id", student.ID).WhereEq("class_id", fromClass.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if old.EndedOn == nil {
		t.Fatal("the old enrollment is still active")
	}
}

func TestFinalizeRollsBackOnCapacity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, fromClass, _, first := promotionFixtures(t, ctx)

	small := createClass(t, ctx, to.ID, fromClass.GradeLevelID, "B", "8B", 1)
	second := studentAt(t, ctx, "2026002")
	if _, err := people.EnrollStudent(ctx, second.ID, fromClass.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, studentID := range []int64{first.ID, second.ID} {
		if _, err := people.AddPromotionDecision(ctx, batch.ID, studentID, peoplemodels.PromotionDecisionPromote, &small.ID, ""); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := people.FinalizePromotionBatch(ctx, batch.ID); err == nil {
		t.Fatal("FinalizePromotionBatch() ignored the full target class")
	}

	count, err := model.Query[peoplemodels.Enrollment]().WhereEq("academic_year_id", to.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("target-year enrollments = %d, want the transaction rolled back", count)
	}

	active, err := model.Query[peoplemodels.Enrollment]().WhereEq("academic_year_id", from.ID).WhereNull("ended_on").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if active != 2 {
		t.Fatalf("active source enrollments = %d, want both still active", active)
	}
}

func TestFinalizeTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, toClass, student := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.AddPromotionDecision(ctx, batch.ID, student.ID, peoplemodels.PromotionDecisionPromote, &toClass.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := people.FinalizePromotionBatch(ctx, batch.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := people.FinalizePromotionBatch(ctx, batch.ID); !isStatus(err, 422) {
		t.Fatalf("second finalize error = %v, want 422", err)
	}
}

func TestFinalizeEmptyBatch(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	from, to, _, _, _ := promotionFixtures(t, ctx)

	batch, err := people.CreatePromotionBatch(ctx, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.FinalizePromotionBatch(ctx, batch.ID); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestBatchIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	from, to, _, _, _ := promotionFixtures(t, ctxA)

	batch, err := people.CreatePromotionBatch(ctxA, from.ID, &to.ID)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.PromotionDecisions(ctxB, batch.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestManagePromotionsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionPromotionsManage)

	if allowed, err := auth.Can(ctx, policies.ManagePromotions(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManagePromotions(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func promotionFixtures(t *testing.T, ctx context.Context) (academicsmodels.AcademicYear, academicsmodels.AcademicYear, academicsmodels.Class, academicsmodels.Class, peoplemodels.Student) {
	t.Helper()

	from := academicYearRow(t, ctx)
	to := nextYear(t, ctx)
	grade := gradeRow(t, ctx)
	fromClass := createClass(t, ctx, from.ID, grade.ID, "A", "7A", 32)
	toClass := createClass(t, ctx, to.ID, grade.ID, "A", "8A", 32)
	student := studentAt(t, ctx, "2026001")

	if _, err := people.EnrollStudent(ctx, student.ID, fromClass.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	return from, to, fromClass, toClass, student
}
