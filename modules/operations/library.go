package operations

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/operations/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionLibraryView guards reading the library.
	PermissionLibraryView = "operations.library.view"
	// PermissionLibraryManage guards catalog and circulation changes.
	PermissionLibraryManage = "operations.library.manage"
)

var (
	libraryCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	libraryISBNPattern = regexp.MustCompile(`^[0-9Xx-]+$`)
)

// BookInput describes a catalog title.
type BookInput struct {
	Title    string
	Author   string
	ISBN     string
	Category string
}

// BorrowerInput names exactly one borrower.
type BorrowerInput struct {
	StudentID *int64
	TeacherID *int64
	StaffID   *int64
}

// CreateBook stores a title for the school in ctx.
func CreateBook(ctx context.Context, in BookInput) (*models.LibraryBook, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 200 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 200 karakter.")
	}

	author, err := optionalText(in.Author, 150, "Penulis")
	if err != nil {
		return nil, err
	}

	isbn, err := optionalText(in.ISBN, 20, "ISBN")
	if err != nil {
		return nil, err
	}
	if isbn != nil && !libraryISBNPattern.MatchString(*isbn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "ISBN tidak valid.")
	}

	category, err := optionalText(in.Category, 60, "Kategori")
	if err != nil {
		return nil, err
	}

	row := &models.LibraryBook{
		SchoolID: schoolID,
		Title:    title,
		Author:   author,
		ISBN:     isbn,
		Category: category,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "ISBN sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Books lists the school's titles.
func Books(ctx context.Context) ([]models.LibraryBook, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.LibraryBook]().WhereEq("school_id", schoolID).OrderBy("title").Get(ctx)
}

// AddCopy registers one physical copy of a title.
func AddCopy(ctx context.Context, bookID int64, copyCode string) (*models.LibraryCopy, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	book, err := model.Query[models.LibraryBook]().WhereEq("id", bookID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Buku tidak ditemukan.")
		}

		return nil, err
	}

	code := strings.TrimSpace(copyCode)
	if len(code) > 40 || !libraryCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kopi tidak valid.")
	}

	row := &models.LibraryCopy{
		SchoolID: schoolID,
		BookID:   book.ID,
		CopyCode: code,
		Status:   models.CopyAvailable,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kopi sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Copies lists a title's copies.
func Copies(ctx context.Context, bookID int64) ([]models.LibraryCopy, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	book, err := model.Query[models.LibraryBook]().WhereEq("id", bookID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Buku tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.LibraryCopy]().WhereEq("book_id", book.ID).OrderBy("copy_code").Get(ctx)
}

// BorrowBook lends an available copy to exactly one borrower.
func BorrowBook(ctx context.Context, copyID int64, borrower BorrowerInput, dueOn date.Date) (*models.LibraryLoan, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	copyRow, err := model.Query[models.LibraryCopy]().WhereEq("id", copyID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kopi tidak ditemukan.")
		}

		return nil, err
	}
	if copyRow.Status != models.CopyAvailable {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kopi tidak tersedia.")
	}

	active, err := model.Query[models.LibraryLoan]().WhereEq("copy_id", copyRow.ID).WhereNull("returned_on").Exists(ctx)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kopi sedang dipinjam.")
	}

	count := 0
	if borrower.StudentID != nil {
		if _, err := model.Query[peoplemodels.Student]().WhereEq("id", *borrower.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, borrowerError(err, "Siswa")
		}
		count++
	}
	if borrower.TeacherID != nil {
		if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", *borrower.TeacherID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, borrowerError(err, "Guru")
		}
		count++
	}
	if borrower.StaffID != nil {
		if _, err := model.Query[peoplemodels.Staff]().WhereEq("id", *borrower.StaffID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			return nil, borrowerError(err, "Staff")
		}
		count++
	}
	if count != 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu peminjam.")
	}

	if dueOn.IsZero() || !dueOn.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal jatuh tempo harus setelah hari ini.")
	}

	var loan *models.LibraryLoan
	err = db.Transaction(ctx, func(ctx context.Context) error {
		loan = &models.LibraryLoan{
			SchoolID:   schoolID,
			CopyID:     copyRow.ID,
			StudentID:  borrower.StudentID,
			TeacherID:  borrower.TeacherID,
			StaffID:    borrower.StaffID,
			BorrowedOn: date.Of(date.Now(ctx)),
			DueOn:      dueOn,
			Status:     models.LoanActive,
		}
		if err := model.Create(ctx, loan); err != nil {
			return err
		}

		return model.Update(ctx, &copyRow, db.Values{"status": models.CopyBorrowed})
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kopi sedang dipinjam.")
		}

		return nil, err
	}

	return loan, nil
}

// ReturnBook closes an active loan and frees the copy.
func ReturnBook(ctx context.Context, loanID int64, returnedOn date.Date) (*models.LibraryLoan, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	loan, err := model.Query[models.LibraryLoan]().WhereEq("id", loanID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Peminjaman tidak ditemukan.")
		}

		return nil, err
	}
	if loan.ReturnedOn != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Peminjaman sudah dikembalikan.")
	}

	returned := returnedOn
	if returned.IsZero() {
		returned = date.Of(date.Now(ctx))
	}
	if returned.Before(loan.BorrowedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal kembali tidak valid.")
	}

	copyRow, err := model.Query[models.LibraryCopy]().WhereEq("id", loan.CopyID).First(ctx)
	if err != nil {
		return nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &loan, db.Values{
			"returned_on": returned,
			"status":      models.LoanReturned,
		}); err != nil {
			return err
		}

		return model.Update(ctx, &copyRow, db.Values{"status": models.CopyAvailable})
	})
	if err != nil {
		return nil, err
	}

	return &loan, nil
}

// Loans lists the school's loans, optionally by status, newest first.
func Loans(ctx context.Context, status models.LoanStatus) ([]models.LibraryLoan, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.LibraryLoan]().WhereEq("school_id", schoolID)
	if status != "" {
		query = query.WhereEq("status", status)
	}

	return query.OrderByDesc("id").Get(ctx)
}

func optionalText(value string, max int, label string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", label, max)
	}

	return &value, nil
}

func borrowerError(err error, label string) error {
	if db.IsNotFound(err) {
		return web.Errorf(http.StatusNotFound, "%s tidak ditemukan.", label)
	}

	return err
}
