package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestAccountingPageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/accounting").
		AssertRedirect("/login")
}

func TestAccountingIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/accounting").
		AssertOK().
		AssertInertia("School/Admin/Finance/Accounting/Index").
		AssertProp("stats.accounts", 0)
}

func TestAccountingJournalFlow(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/accounting/accounts", url.Values{
			"code": {"1-100"}, "name": {"Kas"}, "type": {"asset"},
		}).
		AssertOK()

	cash, err := model.Query[financemodels.AccountingAccount]().WhereEq("school_id", tenant.school.ID).WhereEq("code", "1-100").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	revenue, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "4-100", Name: "Pendapatan", Type: financemodels.AccountRevenue})
	if err != nil {
		t.Fatal(err)
	}

	payload := map[string]any{
		"description": "Penerimaan kas",
		"lines": []map[string]any{
			{"account_id": cash.ID, "debit": "1000", "credit": ""},
			{"account_id": revenue.ID, "debit": "", "credit": "1000"},
		},
	}
	client.ActingAs(&tenant.user).PostJSON("https://demo.example.com/school/accounting/journals", payload).AssertOK()

	journal, err := model.Query[financemodels.JournalEntry]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if journal.Status != financemodels.JournalDraft {
		t.Fatalf("status = %q, want draft", journal.Status)
	}

	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/accounting/journals/"+itoa(journal.ID)+"/post", nil).AssertOK()
	posted, err := model.Query[financemodels.JournalEntry]().WhereEq("id", journal.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if posted.Status != financemodels.JournalPosted || posted.Number == nil {
		t.Fatalf("journal = %+v, want posted with a number", posted)
	}
}

func TestAccountingRejectsUnbalancedJournal(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	first, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "1-100", Name: "Kas", Type: financemodels.AccountAsset})
	if err != nil {
		t.Fatal(err)
	}
	second, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "4-100", Name: "Pendapatan", Type: financemodels.AccountRevenue})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).WithoutRedirects().PostJSON("https://demo.example.com/school/accounting/journals", map[string]any{
		"description": "Tidak seimbang",
		"lines": []map[string]any{
			{"account_id": first.ID, "debit": "1000", "credit": ""},
			{"account_id": second.ID, "debit": "", "credit": "900"},
		},
	}).AssertStatus(422)
}

func TestAccountingIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	ctx := platform.WithSchool(client.Context(), &first.school)

	debit, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "1-100", Name: "Kas", Type: financemodels.AccountAsset})
	if err != nil {
		t.Fatal(err)
	}
	credit, err := finance.CreateAccount(ctx, finance.AccountInput{Code: "4-100", Name: "Pendapatan", Type: financemodels.AccountRevenue})
	if err != nil {
		t.Fatal(err)
	}
	journal, err := finance.CreateJournalEntry(ctx, finance.JournalInput{
		Description: "Kas",
		Lines: []finance.JournalLineInput{
			{AccountID: debit.ID, Debit: featureDecimal(t, "1000")},
			{AccountID: credit.ID, Credit: featureDecimal(t, "1000")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/accounting/journals/"+itoa(journal.ID)+"/post", nil).
		AssertForbidden()
}
