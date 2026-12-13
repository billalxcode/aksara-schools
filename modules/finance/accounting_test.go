package finance_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAccount(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	account, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "1-100", Name: "  Kas  ", Type: financemodels.AccountAsset})
	if err != nil {
		t.Fatal(err)
	}
	if account.Name != "Kas" || account.Type != financemodels.AccountAsset {
		t.Fatalf("account = %+v, want the trimmed name and asset type", account)
	}

	rows, err := finance.Accounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("accounts = %d, want 1", len(rows))
	}
}

func TestAccountValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []finance.AccountInput{
		{Code: "A-100", Name: "Kas"},
		{Code: "1-100", Name: " "},
		{Code: "1-100", Name: "Kas", Type: "cash"},
	}
	for _, in := range cases {
		if _, err := finance.CreateAccount(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateAccount(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestAccountDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := finance.AccountInput{Code: "1-100", Name: "Kas"}
	if _, err := finance.CreateAccount(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Kas Lain"
	if _, err := finance.CreateAccount(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateJournalEntry(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	entry := journalIn(t, ctx)
	if entry.Status != financemodels.JournalDraft || entry.Number != nil {
		t.Fatalf("entry = %+v, want a draft without a number", entry)
	}
}

func TestJournalRejectsUnbalanced(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	debit := accountIn(t, ctx, "1-100", financemodels.AccountAsset)
	credit := accountIn(t, ctx, "4-100", financemodels.AccountRevenue)

	_, err := finance.CreateJournalEntry(ctx, finance.JournalInput{
		Description: "Tidak seimbang",
		Lines: []finance.JournalLineInput{
			{AccountID: debit.ID, Debit: numeric.MustParse("1000")},
			{AccountID: credit.ID, Credit: numeric.MustParse("900")},
		},
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestJournalLineRequiresOneSide(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	account := accountIn(t, ctx, "1-100", financemodels.AccountAsset)
	other := accountIn(t, ctx, "2-100", financemodels.AccountLiability)

	cases := [][]finance.JournalLineInput{
		{{AccountID: account.ID, Debit: numeric.MustParse("1000"), Credit: numeric.MustParse("1000")}, {AccountID: other.ID, Credit: numeric.MustParse("1000")}},
		{{AccountID: account.ID}, {AccountID: other.ID}},
	}
	for _, lines := range cases {
		if _, err := finance.CreateJournalEntry(ctx, finance.JournalInput{Description: "Invalid", Lines: lines}); !isStatus(err, 422) {
			t.Errorf("error = %v, want 422", err)
		}
	}
}

func TestJournalRequiresTwoLines(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	account := accountIn(t, ctx, "1-100", financemodels.AccountAsset)

	_, err := finance.CreateJournalEntry(ctx, finance.JournalInput{
		Description: "Satu baris",
		Lines:       []finance.JournalLineInput{{AccountID: account.ID, Debit: numeric.MustParse("1000")}},
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestJournalAccountIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	account := accountIn(t, ctx, "1-100", financemodels.AccountAsset)
	otherAccount := accountIn(t, other.ctx, "1-100", financemodels.AccountAsset)

	_, err := finance.CreateJournalEntry(ctx, finance.JournalInput{
		Description: "Lintas sekolah",
		Lines: []finance.JournalLineInput{
			{AccountID: account.ID, Debit: numeric.MustParse("1000")},
			{AccountID: otherAccount.ID, Credit: numeric.MustParse("1000")},
		},
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestJournalValidatesHeader(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	account := accountIn(t, ctx, "1-100", financemodels.AccountAsset)
	other := accountIn(t, ctx, "2-100", financemodels.AccountLiability)
	lines := []finance.JournalLineInput{
		{AccountID: account.ID, Debit: numeric.MustParse("1000")},
		{AccountID: other.ID, Credit: numeric.MustParse("1000")},
	}

	if _, err := finance.CreateJournalEntry(ctx, finance.JournalInput{Description: " ", Lines: lines}); !isStatus(err, 422) {
		t.Fatalf("description error = %v, want 422", err)
	}
	if _, err := finance.CreateJournalEntry(ctx, finance.JournalInput{Description: "Masa depan", EntryDate: parseDate(t, "2999-01-01"), Lines: lines}); !isStatus(err, 422) {
		t.Fatalf("date error = %v, want 422", err)
	}
}

func TestPostJournalEntry(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := journalIn(t, ctx)

	posted, err := finance.PostJournalEntry(ctx, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if posted.Status != financemodels.JournalPosted || posted.Number == nil || posted.PostedAt == nil {
		t.Fatalf("entry = %+v, want posted with number and time", posted)
	}
	if (*posted.Number)[:3] != "JE-" {
		t.Fatalf("number = %q, want the JE- prefix", *posted.Number)
	}

	if _, err := finance.PostJournalEntry(ctx, entry.ID); !isStatus(err, 422) {
		t.Fatalf("second post error = %v, want 422", err)
	}
}

func TestJournalEntriesFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := journalIn(t, ctx)
	second := journalIn(t, ctx)

	if _, err := finance.PostJournalEntry(ctx, first.ID); err != nil {
		t.Fatal(err)
	}

	posted, err := finance.JournalEntries(ctx, financemodels.JournalPosted)
	if err != nil {
		t.Fatal(err)
	}
	if len(posted) != 1 || posted[0].ID != first.ID {
		t.Fatalf("posted = %+v, want only the posted journal", posted)
	}

	all, err := finance.JournalEntries(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || second.ID == 0 {
		t.Fatalf("all = %d, want 2", len(all))
	}

	if _, err := finance.JournalEntries(ctx, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
}

func TestJournalEntryDetailLoadsLines(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := journalIn(t, ctx)

	detail, err := finance.JournalEntry(ctx, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(detail.Lines))
	}
}

func TestAccountingIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := otherSchool(t, client)
	entry := journalIn(t, other.ctx)

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	if _, err := finance.JournalEntry(ctx, entry.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewAccountingPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionAccountingView)

	if allowed, err := auth.Can(ctx, policies.ViewAccounting(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewAccounting(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageAccountingPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, finance.PermissionAccountingManage)

	if allowed, err := auth.Can(ctx, policies.ManageAccounting(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func accountIn(t *testing.T, ctx context.Context, code string, accountType financemodels.AccountType) financemodels.AccountingAccount {
	t.Helper()

	account, err := finance.CreateAccount(ctx, finance.AccountInput{Code: code, Name: code, Type: accountType})
	if err != nil {
		t.Fatal(err)
	}

	return *account
}

var journalSeq int

func journalIn(t *testing.T, ctx context.Context) financemodels.JournalEntry {
	t.Helper()

	journalSeq++
	debit := accountIn(t, ctx, fmt.Sprintf("1-%04d", journalSeq), financemodels.AccountAsset)
	credit := accountIn(t, ctx, fmt.Sprintf("4-%04d", journalSeq), financemodels.AccountRevenue)

	entry, err := finance.CreateJournalEntry(ctx, finance.JournalInput{
		Description: "Penerimaan kas",
		Lines: []finance.JournalLineInput{
			{AccountID: debit.ID, Debit: numeric.MustParse("1000")},
			{AccountID: credit.ID, Credit: numeric.MustParse("1000")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	return *entry
}
