package finance

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/finance/models"
	"app/modules/platform"
)

const (
	// PermissionAccountingView guards reading journals.
	PermissionAccountingView = "finance.accounting.view"
	// PermissionAccountingManage guards changing journals.
	PermissionAccountingManage = "finance.accounting.manage"
)

var accountCodePattern = regexp.MustCompile(`^[0-9][0-9._-]*$`)

// AccountInput describes a ledger account.
type AccountInput struct {
	Code string
	Name string
	Type models.AccountType
}

// JournalLineInput describes one side of a journal.
type JournalLineInput struct {
	AccountID   int64
	Debit       numeric.Decimal
	Credit      numeric.Decimal
	Description string
}

// JournalInput describes a balanced journal.
type JournalInput struct {
	EntryDate   date.Date
	Description string
	Lines       []JournalLineInput
	CreatedBy   *int64
}

// CreateAccount stores an account for the school in ctx.
func CreateAccount(ctx context.Context, in AccountInput) (*models.AccountingAccount, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 20 || !accountCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode akun tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama akun wajib diisi maksimal 100 karakter.")
	}

	accountType := in.Type
	if accountType == "" {
		accountType = models.AccountAsset
	}
	if !accountType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe akun tidak valid.")
	}

	row := &models.AccountingAccount{SchoolID: schoolID, Code: code, Name: name, Type: accountType, IsActive: true}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode akun sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Accounts lists the school's accounts.
func Accounts(ctx context.Context) ([]models.AccountingAccount, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AccountingAccount]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// CreateJournalEntry stores a balanced draft journal with its lines.
func CreateJournalEntry(ctx context.Context, in JournalInput) (*models.JournalEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	entryDate := in.EntryDate
	if entryDate.IsZero() {
		entryDate = date.Of(date.Now(ctx))
	}
	if entryDate.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal jurnal tidak boleh di masa depan.")
	}

	description := strings.TrimSpace(in.Description)
	if description == "" || len(description) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi wajib diisi maksimal 255 karakter.")
	}

	if len(in.Lines) < 2 || len(in.Lines) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jurnal harus memiliki 2 sampai 100 baris.")
	}

	var totalDebit, totalCredit numeric.Decimal
	lines := make([]models.JournalLine, 0, len(in.Lines))
	for _, line := range in.Lines {
		if _, err := model.Query[models.AccountingAccount]().WhereEq("id", line.AccountID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Akun tidak ditemukan.")
			}

			return nil, err
		}

		if line.Debit.Sign() < 0 || line.Credit.Sign() < 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Debit dan kredit tidak boleh negatif.")
		}
		if !((line.Debit.Sign() > 0 && line.Credit.IsZero()) || (line.Credit.Sign() > 0 && line.Debit.IsZero())) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Setiap baris harus tepat satu sisi debit atau kredit.")
		}

		lineDescription, err := optionalVendorText(line.Description, 255, "Deskripsi baris")
		if err != nil {
			return nil, err
		}

		totalDebit = totalDebit.Add(line.Debit)
		totalCredit = totalCredit.Add(line.Credit)
		lines = append(lines, models.JournalLine{
			AccountID:   line.AccountID,
			Debit:       line.Debit,
			Credit:      line.Credit,
			Description: lineDescription,
		})
	}
	if !totalDebit.Equal(totalCredit) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Debit dan kredit tidak seimbang.")
	}

	var entry *models.JournalEntry
	err = db.Transaction(ctx, func(ctx context.Context) error {
		entry = &models.JournalEntry{
			SchoolID:    schoolID,
			EntryDate:   entryDate,
			Description: description,
			Status:      models.JournalDraft,
			CreatedBy:   in.CreatedBy,
		}
		if err := model.Create(ctx, entry); err != nil {
			return err
		}

		for i := range lines {
			lines[i].SchoolID = schoolID
			lines[i].JournalEntryID = entry.ID
			if err := model.Create(ctx, &lines[i]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return entry, nil
}

// PostJournalEntry assigns the number and posts a draft journal.
func PostJournalEntry(ctx context.Context, id int64) (*models.JournalEntry, error) {
	row, err := journalRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.JournalDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jurnal tidak dapat diposting.")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		number := fmt.Sprintf("JE-%d-%06d", row.EntryDate.Year, row.ID)

		return model.Update(ctx, row, db.Values{
			"status":    models.JournalPosted,
			"number":    number,
			"posted_at": date.Now(ctx).UTC(),
		})
	})
	if err != nil {
		return nil, err
	}

	return row, nil
}

// JournalEntries lists the school's journals, optionally by status, newest
// first.
func JournalEntries(ctx context.Context, status models.JournalStatus) ([]models.JournalEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.JournalEntry]().WhereEq("school_id", schoolID)
	if status != "" {
		if !status.Valid() {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Status jurnal tidak valid.")
		}
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("entry_date").OrderByDesc("id").Get(ctx)
}

// JournalEntry returns one journal with its lines.
func JournalEntry(ctx context.Context, id int64) (*models.JournalEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.JournalEntry]().WhereEq("id", id).WhereEq("school_id", schoolID).With("lines").First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Jurnal tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func journalRow(ctx context.Context, id int64) (*models.JournalEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.JournalEntry]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Jurnal tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
