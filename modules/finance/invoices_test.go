package finance_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateFeeType(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	feeType, err := finance.CreateStudentFeeType(ctx, finance.FeeTypeInput{Code: "spp", Name: "SPP", DefaultAmount: numeric.MustParse("500000")})
	if err != nil {
		t.Fatal(err)
	}
	if feeType.Code != "spp" {
		t.Fatalf("fee type = %+v, want the stored code", feeType)
	}

	rows, err := finance.StudentFeeTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("types = %d, want 1", len(rows))
	}
}

func TestFeeTypeValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []finance.FeeTypeInput{
		{Code: "SPP", Name: "SPP"},
		{Code: "spp", Name: " "},
		{Code: "spp", Name: "SPP", DefaultAmount: numeric.MustParse("-1")},
	}
	for _, in := range cases {
		if _, err := finance.CreateStudentFeeType(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateStudentFeeType(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestFeeTypeDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := finance.FeeTypeInput{Code: "spp", Name: "SPP"}
	if _, err := finance.CreateStudentFeeType(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := finance.CreateStudentFeeType(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026001")
	spp := feeTypeForTest(t, ctx, "spp")
	exam := feeTypeForTest(t, ctx, "ujian")

	invoice, err := finance.CreateStudentInvoice(ctx, finance.InvoiceInput{
		StudentID: student.ID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines: []finance.InvoiceLineInput{
			{FeeTypeID: &spp.ID, Description: "SPP Agustus", Amount: numeric.MustParse("500000")},
			{FeeTypeID: &exam.ID, Description: "Ujian", Amount: numeric.MustParse("100000")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if invoice.Status != financemodels.InvoiceStatusDraft {
		t.Fatalf("status = %q, want draft", invoice.Status)
	}
	if !invoice.Total.Equal(numeric.MustParse("600000")) {
		t.Fatalf("total = %s, want 600000", invoice.Total)
	}
	if invoice.Number != nil {
		t.Fatalf("number = %v, want no number before issuing", invoice.Number)
	}
}

func TestInvoiceValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026001")
	feeType := feeTypeForTest(t, ctx, "spp")

	valid := finance.InvoiceInput{
		StudentID: student.ID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines:     []finance.InvoiceLineInput{{FeeTypeID: &feeType.ID, Description: "SPP", Amount: numeric.MustParse("1000")}},
	}
	long := make([]byte, 2001)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]func(*finance.InvoiceInput){
		"due before issued": func(in *finance.InvoiceInput) {
			in.IssuedOn = parseDate(t, "2026-08-10")
			in.DueOn = parseDate(t, "2026-08-01")
		},
		"zero due": func(in *finance.InvoiceInput) { in.DueOn = date.Date{} },
		"no lines": func(in *finance.InvoiceInput) { in.Lines = nil },
		"empty description": func(in *finance.InvoiceInput) {
			in.Lines = []finance.InvoiceLineInput{{Description: " ", Amount: numeric.MustParse("1000")}}
		},
		"zero amount": func(in *finance.InvoiceInput) {
			in.Lines = []finance.InvoiceLineInput{{Description: "SPP", Amount: numeric.MustParse("0")}}
		},
		"long notes": func(in *finance.InvoiceInput) { in.Notes = string(long) },
		"too many lines": func(in *finance.InvoiceInput) {
			lines := make([]finance.InvoiceLineInput, 51)
			for i := range lines {
				lines[i] = finance.InvoiceLineInput{Description: "SPP", Amount: numeric.MustParse("1000")}
			}
			in.Lines = lines
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := finance.CreateStudentInvoice(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestInvoiceTermMustMatchYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026001")
	year := yearForTest(t, ctx)
	next := nextYearForTest(t, ctx)
	term := termForTest(t, ctx, year.ID, 1)

	_, err := finance.CreateStudentInvoice(ctx, finance.InvoiceInput{
		StudentID: student.ID, AcademicYearID: &next.ID, TermID: &term.ID,
		IssuedOn: parseDate(t, "2026-08-01"), DueOn: parseDate(t, "2026-08-10"),
		Lines: []finance.InvoiceLineInput{{Description: "SPP", Amount: numeric.MustParse("1000")}},
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestInvoiceRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026001")

	base := finance.InvoiceInput{
		StudentID: student.ID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines:     []finance.InvoiceLineInput{{Description: "SPP", Amount: numeric.MustParse("1000")}},
	}

	studentCase := base
	studentCase.StudentID = other.student.ID
	if _, err := finance.CreateStudentInvoice(ctx, studentCase); !isStatus(err, 404) {
		t.Fatalf("student error = %v, want 404", err)
	}

	yearCase := base
	yearCase.AcademicYearID = &other.year.ID
	if _, err := finance.CreateStudentInvoice(ctx, yearCase); !isStatus(err, 404) {
		t.Fatalf("year error = %v, want 404", err)
	}

	feeCase := base
	feeCase.Lines = []finance.InvoiceLineInput{{FeeTypeID: &other.feeType.ID, Description: "SPP", Amount: numeric.MustParse("1000")}}
	if _, err := finance.CreateStudentInvoice(ctx, feeCase); !isStatus(err, 404) {
		t.Fatalf("fee type error = %v, want 404", err)
	}

}

func TestIssueInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := invoiceForTest(t, ctx)

	issued, err := finance.IssueStudentInvoice(ctx, invoice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Status != financemodels.InvoiceStatusIssued || issued.Number == nil {
		t.Fatalf("invoice = %+v, want issued with a number", issued)
	}
	if len(*issued.Number) == 0 || (*issued.Number)[:4] != "INV-" {
		t.Fatalf("number = %q, want the INV- prefix", *issued.Number)
	}

	if _, err := finance.IssueStudentInvoice(ctx, invoice.ID); !isStatus(err, 422) {
		t.Fatalf("second issue error = %v, want 422", err)
	}
}

func TestCancelInvoice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := invoiceForTest(t, ctx)

	if _, err := finance.IssueStudentInvoice(ctx, invoice.ID); err != nil {
		t.Fatal(err)
	}
	cancelled, err := finance.CancelStudentInvoice(ctx, invoice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != financemodels.InvoiceStatusCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}

	if _, err := finance.CancelStudentInvoice(ctx, invoice.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}
}

func TestInvoicesFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentForTest(t, ctx, "2026FILTER")
	feeType := feeTypeForTest(t, ctx, "spp")
	first := invoiceForStudent(t, ctx, student.ID, feeType.ID)
	second := invoiceForStudent(t, ctx, student.ID, feeType.ID)

	if _, err := finance.IssueStudentInvoice(ctx, first.ID); err != nil {
		t.Fatal(err)
	}

	issued, err := finance.StudentInvoices(ctx, 0, financemodels.InvoiceStatusIssued)
	if err != nil {
		t.Fatal(err)
	}
	if len(issued) != 1 || issued[0].ID != first.ID {
		t.Fatalf("issued = %+v, want only the issued invoice", issued)
	}

	all, err := finance.StudentInvoices(ctx, student.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || second.ID == 0 {
		t.Fatalf("all = %d, want 2 for the student", len(all))
	}

	if _, err := finance.StudentInvoices(ctx, 0, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid filter error = %v, want 422", err)
	}
}

func TestInvoiceDetailLoadsLines(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	invoice := invoiceForTest(t, ctx)

	detail, err := finance.StudentInvoice(ctx, invoice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 1 || detail.Lines[0].Description != "SPP" {
		t.Fatalf("lines = %+v, want the stored line", detail.Lines)
	}
}

func TestInvoicesAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	invoice, err := finance.CreateStudentInvoice(other.ctx, finance.InvoiceInput{
		StudentID: other.student.ID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines:     []finance.InvoiceLineInput{{Description: "SPP", Amount: numeric.MustParse("1000")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	if _, err := finance.StudentInvoice(ctx, invoice.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewInvoicesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionInvoicesView)

	if allowed, err := auth.Can(ctx, policies.ViewInvoices(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewInvoices(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageInvoicesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionInvoicesManage)

	if allowed, err := auth.Can(ctx, policies.ManageInvoices(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

type otherFixtures struct {
	ctx     context.Context
	student peoplemodels.Student
	year    academicsmodels.AcademicYear
	feeType financemodels.StudentFeeType
}

func otherSchool(t *testing.T, client *laraveltest.Client) otherFixtures {
	t.Helper()

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	return otherFixtures{
		ctx:     ctx,
		student: studentForTest(t, ctx, "2026001"),
		year:    yearForTest(t, ctx),
		feeType: feeTypeForTest(t, ctx, "spp"),
	}
}

func studentForTest(t *testing.T, ctx context.Context, nis string) peoplemodels.Student {
	t.Helper()

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: nis, Name: "Siswa " + nis, Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func yearForTest(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: parseDate(t, "2026-07-01"), EndsOn: parseDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func nextYearForTest(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2027/2028", StartsOn: parseDate(t, "2027-07-01"), EndsOn: parseDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func termForTest(t *testing.T, ctx context.Context, yearID int64, sequence int) academicsmodels.Term {
	t.Helper()

	starts, ends := "2026-07-15", "2026-12-20"
	if sequence == 2 {
		starts, ends = "2027-01-05", "2027-06-20"
	}

	term, err := academics.CreateTerm(ctx, yearID, academics.TermInput{
		Name: "Semester", Sequence: sequence, StartsOn: parseDate(t, starts), EndsOn: parseDate(t, ends),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *term
}

func feeTypeForTest(t *testing.T, ctx context.Context, code string) financemodels.StudentFeeType {
	t.Helper()

	row, err := finance.CreateStudentFeeType(ctx, finance.FeeTypeInput{Code: code, Name: code, DefaultAmount: numeric.MustParse("1000")})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}

var invoiceSeq int

func invoiceForTest(t *testing.T, ctx context.Context) financemodels.StudentInvoice {
	t.Helper()

	invoiceSeq++
	student := studentForTest(t, ctx, fmt.Sprintf("S%04d", invoiceSeq))
	feeType := feeTypeForTest(t, ctx, fmt.Sprintf("fee_%04d", invoiceSeq))

	return invoiceForStudent(t, ctx, student.ID, feeType.ID)
}

func invoiceForStudent(t *testing.T, ctx context.Context, studentID, feeTypeID int64) financemodels.StudentInvoice {
	t.Helper()

	invoice, err := finance.CreateStudentInvoice(ctx, finance.InvoiceInput{
		StudentID: studentID,
		IssuedOn:  parseDate(t, "2026-08-01"),
		DueOn:     parseDate(t, "2026-08-10"),
		Lines:     []finance.InvoiceLineInput{{FeeTypeID: &feeTypeID, Description: "SPP", Amount: numeric.MustParse("1000")}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return *invoice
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
