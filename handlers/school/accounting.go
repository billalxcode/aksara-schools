package school

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/finance"
	financemodels "app/modules/finance/models"
	"app/modules/platform"
)

var accountTypes = []string{"asset", "liability", "equity", "revenue", "expense"}

type accountingIndexQuery struct {
	JournalID int64  `json:"journal_id"`
	Status    string `json:"status"`
	Page      int    `json:"page"`
}

// AccountForm creates a ledger account.
type AccountForm struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Rules validates the account body.
func (f *AccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(accountTypes...)),
	)
}

// JournalLineForm is one debit or credit row.
type JournalLineForm struct {
	AccountID   int64  `json:"account_id"`
	Debit       string `json:"debit"`
	Credit      string `json:"credit"`
	Description string `json:"description"`
}

// JournalForm creates a journal with its lines.
type JournalForm struct {
	EntryDate   string            `json:"entry_date"`
	Description string            `json:"description"`
	Lines       []JournalLineForm `json:"lines"`
}

// Rules validates the journal header.
func (f *JournalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Required, rule.Max(255)),
	)
}

// AccountingPage renders accounts, journals, and the selected journal.
func AccountingPage(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params accountingIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	accountRows, err := finance.Accounts(r)
	if err != nil {
		return web.Fail(err)
	}
	accountNames := make(map[int64]string, len(accountRows))
	for _, account := range accountRows {
		accountNames[account.ID] = account.Name + " (" + account.Code + ")"
	}

	query := model.Query[financemodels.JournalEntry]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	journalRows, err := query.With("lines").OrderByDesc("entry_date").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	selectedJournalID := params.JournalID
	if selectedJournalID == 0 && len(journalRows) > 0 {
		selectedJournalID = journalRows[0].ID
	}

	journals := make([]inertia.Props, 0, len(journalRows))
	for _, journal := range journalRows {
		debit := numeric.Decimal{}
		for _, line := range journal.Lines {
			debit = debit.Add(line.Debit)
		}
		item := inertia.Props{
			"id": journal.ID, "description": journal.Description, "status": journal.Status,
			"entryDate": journal.EntryDate.String(), "total": debit.String(),
		}
		if journal.Number != nil {
			item["number"] = *journal.Number
		}
		journals = append(journals, item)
	}

	var selected inertia.Props
	if selectedJournalID != 0 {
		journal, err := model.Query[financemodels.JournalEntry]().
			WhereEq("id", selectedJournalID).
			WhereEq("school_id", school.ID).
			With("lines").
			First(r)
		if err != nil {
			return web.Fail(err)
		}

		lines := make([]inertia.Props, 0, len(journal.Lines))
		var debit, credit numeric.Decimal
		for _, line := range journal.Lines {
			debit = debit.Add(line.Debit)
			credit = credit.Add(line.Credit)
			lines = append(lines, inertia.Props{
				"id": line.ID, "account": accountNames[line.AccountID],
				"debit": line.Debit.String(), "credit": line.Credit.String(), "description": line.Description,
			})
		}

		selected = inertia.Props{
			"id": journal.ID, "description": journal.Description, "status": journal.Status,
			"entryDate": journal.EntryDate.String(), "lines": lines,
			"totals": inertia.Props{"debit": debit.String(), "credit": credit.String()},
		}
		if journal.Number != nil {
			selected["number"] = *journal.Number
		}
		if journal.PostedAt != nil {
			selected["postedAt"] = journal.PostedAt.Format("2006-01-02T15:04:05Z07:00")
		}
	}

	accounts := make([]inertia.Props, 0, len(accountRows))
	typeCounts := map[financemodels.AccountType]int{}
	for _, account := range accountRows {
		typeCounts[account.Type]++
		accounts = append(accounts, inertia.Props{
			"id": account.ID, "code": account.Code, "name": account.Name, "type": account.Type,
		})
	}

	draft, err := model.Query[financemodels.JournalEntry]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.JournalDraft).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	posted, err := model.Query[financemodels.JournalEntry]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.JournalPosted).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Finance/Accounting/Index", inertia.Props{
		"accounts":     accounts,
		"journals":     journals,
		"journal":      selected,
		"accountTypes": accountTypes,
		"filters":      inertia.Props{"journalId": selectedJournalID, "status": params.Status},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{"accounts": len(accounts), "draft": draft, "posted": posted, "byType": typeCounts},
	})
}

// StoreAccount creates an account.
func StoreAccount(r *web.Request) *web.Response {
	form, err := r.Validate[AccountForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := finance.CreateAccount(r, finance.AccountInput{Code: form.Code, Name: form.Name, Type: financemodels.AccountType(form.Type)}); err != nil {
		if isUnprocessable(err) {
			return fieldError("code", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Akun dibuat.")
}

// StoreJournal creates a balanced draft journal.
func StoreJournal(r *web.Request) *web.Response {
	form, err := r.Validate[JournalForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Lines) < 2 {
		return fieldError("lines", "Jurnal membutuhkan minimal dua baris.")
	}

	entryDate, failure := parseOptionalDate(r, "entry_date", form.EntryDate)
	if failure != nil {
		return failure
	}

	lines := make([]finance.JournalLineInput, 0, len(form.Lines))
	for _, line := range form.Lines {
		debit := numeric.Decimal{}
		if line.Debit != "" {
			if debit, err = numeric.Parse(line.Debit); err != nil {
				return fieldError("lines", "Debit harus angka.")
			}
		}
		credit := numeric.Decimal{}
		if line.Credit != "" {
			if credit, err = numeric.Parse(line.Credit); err != nil {
				return fieldError("lines", "Kredit harus angka.")
			}
		}
		lines = append(lines, finance.JournalLineInput{
			AccountID: line.AccountID, Debit: debit, Credit: credit, Description: line.Description,
		})
	}

	if _, err := finance.CreateJournalEntry(r, finance.JournalInput{
		EntryDate: entryDate, Description: form.Description, Lines: lines, CreatedBy: currentUserID(r),
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("lines", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Jurnal dibuat.")
}

// PostJournal posts a draft journal.
func PostJournal(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("journal"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := finance.PostJournalEntry(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Jurnal diposting.")
}
