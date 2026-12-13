package operations_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateBook(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	book, err := operations.CreateBook(ctx, operations.BookInput{Title: "  Matematika Dasar  ", Author: "Budi", ISBN: "978-123"})
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "Matematika Dasar" || book.Author == nil || *book.Author != "Budi" {
		t.Fatalf("book = %+v, want the trimmed title and author", book)
	}

	rows, err := operations.Books(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("books = %d, want 1", len(rows))
	}
}

func TestBookValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []operations.BookInput{
		{Title: " "},
		{Title: "Buku", ISBN: "abc"},
	}
	for _, in := range cases {
		if _, err := operations.CreateBook(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateBook(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestDuplicateISBN(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.BookInput{Title: "Buku", ISBN: "978-123"}
	if _, err := operations.CreateBook(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Title = "Buku Lain"
	if _, err := operations.CreateBook(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate ISBN error = %v, want 422", err)
	}
}

func TestAddCopy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	book := bookIn(t, ctx)

	copyRow, err := operations.AddCopy(ctx, book.ID, "  K-001  ")
	if err != nil {
		t.Fatal(err)
	}
	if copyRow.CopyCode != "K-001" || copyRow.Status != operationsmodels.CopyAvailable {
		t.Fatalf("copy = %+v, want an available trimmed copy", copyRow)
	}

	rows, err := operations.Copies(ctx, book.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("copies = %d, want 1", len(rows))
	}
}

func TestCopyCodeUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	book := bookIn(t, ctx)

	if _, err := operations.AddCopy(ctx, book.ID, "K-001"); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.AddCopy(ctx, book.ID, "K-001"); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCopyBookIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	book := bookIn(t, ctxA)

	if _, err := operations.AddCopy(ctxB, book.ID, "K-001"); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestBorrowBook(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	student := studentIn(t, ctx)

	loan, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2026-12-20"))
	if err != nil {
		t.Fatal(err)
	}
	if loan.Status != operationsmodels.LoanActive || loan.StudentID == nil {
		t.Fatalf("loan = %+v, want an active student loan", loan)
	}

	stored, err := operations.Copies(ctx, copyRow.BookID)
	if err != nil {
		t.Fatal(err)
	}
	if stored[0].Status != operationsmodels.CopyBorrowed {
		t.Fatalf("copy status = %q, want borrowed", stored[0].Status)
	}
}

func TestBorrowUnavailableCopy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	first := studentIn(t, ctx)
	second := studentIn(t, ctx)

	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &first.ID}, parseDate(t, "2026-12-20")); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &second.ID}, parseDate(t, "2026-12-20")); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestBorrowRequiresExactlyOneBorrower(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	student := studentIn(t, ctx)
	teacher := teacherIn(t, ctx)

	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{}, parseDate(t, "2026-12-20")); !isStatus(err, 422) {
		t.Fatalf("none error = %v, want 422", err)
	}
	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID, TeacherID: &teacher.ID}, parseDate(t, "2026-12-20")); !isStatus(err, 422) {
		t.Fatalf("two error = %v, want 422", err)
	}
}

func TestBorrowBorrowerIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	copyRow := copyIn(t, ctxA, "K-001")
	studentA := studentIn(t, ctxA)

	if _, err := operations.BorrowBook(ctxB, copyRow.ID, operations.BorrowerInput{StudentID: &studentA.ID}, parseDate(t, "2026-12-20")); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestBorrowValidatesDueDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	student := studentIn(t, ctx)

	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID}, date.Date{}); !isStatus(err, 422) {
		t.Fatalf("zero error = %v, want 422", err)
	}
	if _, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2020-01-01")); !isStatus(err, 422) {
		t.Fatalf("past error = %v, want 422", err)
	}
}

func TestReturnBook(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	student := studentIn(t, ctx)

	loan, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2026-12-20"))
	if err != nil {
		t.Fatal(err)
	}

	returned, err := operations.ReturnBook(ctx, loan.ID, date.Date{})
	if err != nil {
		t.Fatal(err)
	}
	if returned.ReturnedOn == nil || returned.Status != operationsmodels.LoanReturned {
		t.Fatalf("loan = %+v, want returned with a date", returned)
	}

	copies, err := operations.Copies(ctx, copyRow.BookID)
	if err != nil {
		t.Fatal(err)
	}
	if copies[0].Status != operationsmodels.CopyAvailable {
		t.Fatalf("copy status = %q, want available", copies[0].Status)
	}

	if _, err := operations.ReturnBook(ctx, loan.ID, date.Date{}); !isStatus(err, 422) {
		t.Fatalf("second return error = %v, want 422", err)
	}
}

func TestReturnValidatesDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	copyRow := copyIn(t, ctx, "K-001")
	student := studentIn(t, ctx)

	loan, err := operations.BorrowBook(ctx, copyRow.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2026-12-20"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := operations.ReturnBook(ctx, loan.ID, parseDate(t, "2020-01-01")); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestLoansFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	firstCopy := copyIn(t, ctx, "K-001")
	secondCopy := copyIn(t, ctx, "K-002")
	student := studentIn(t, ctx)

	first, err := operations.BorrowBook(ctx, firstCopy.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2026-12-20"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.BorrowBook(ctx, secondCopy.ID, operations.BorrowerInput{StudentID: &student.ID}, parseDate(t, "2026-12-20")); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.ReturnBook(ctx, first.ID, date.Date{}); err != nil {
		t.Fatal(err)
	}

	active, err := operations.Loans(ctx, operationsmodels.LoanActive)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 {
		t.Fatalf("active loans = %d, want 1", len(active))
	}
}

func TestViewLibraryPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionLibraryView)

	if allowed, err := auth.Can(ctx, policies.ViewLibrary(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewLibrary(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageLibraryPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionLibraryManage)

	if allowed, err := auth.Can(ctx, policies.ManageLibrary(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func bookIn(t *testing.T, ctx context.Context) operationsmodels.LibraryBook {
	t.Helper()

	book, err := operations.CreateBook(ctx, operations.BookInput{Title: "Buku"})
	if err != nil {
		t.Fatal(err)
	}

	return *book
}

func copyIn(t *testing.T, ctx context.Context, code string) operationsmodels.LibraryCopy {
	t.Helper()

	book := bookIn(t, ctx)
	copyRow, err := operations.AddCopy(ctx, book.ID, code)
	if err != nil {
		t.Fatal(err)
	}

	return *copyRow
}

var personSeq int

func studentIn(t *testing.T, ctx context.Context) peoplemodels.Student {
	t.Helper()

	personSeq++
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: fmt.Sprintf("S%04d", personSeq), Name: "Siswa", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func teacherIn(t *testing.T, ctx context.Context) peoplemodels.Teacher {
	t.Helper()

	personSeq++
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: fmt.Sprintf("G%04d", personSeq), Name: "Guru", Gender: peoplemodels.GenderFemale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func permissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}

func parseDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
