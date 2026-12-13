package models

import (
	"time"

	"go.laravel.com/date"

	peoplemodels "app/modules/people/models"
)

// LoanStatus is the state of a loan.
type LoanStatus string

const (
	LoanActive   LoanStatus = "active"
	LoanReturned LoanStatus = "returned"
	LoanOverdue  LoanStatus = "overdue"
	LoanLost     LoanStatus = "lost"
)

// LibraryLoan is one copy lent to exactly one student, teacher, or staff
// member.
type LibraryLoan struct {
	ID         int64      `json:"id"`
	SchoolID   int64      `json:"school_id"`
	CopyID     int64      `json:"copy_id"`
	StudentID  *int64     `json:"student_id"`
	TeacherID  *int64     `json:"teacher_id"`
	StaffID    *int64     `json:"staff_id"`
	BorrowedOn date.Date  `json:"borrowed_on"`
	DueOn      date.Date  `json:"due_on"`
	ReturnedOn *date.Date `json:"returned_on"`
	Status     LoanStatus `json:"status" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Copy    *LibraryCopy          `json:"copy,omitzero" model:"belongs_to"`
	Student *peoplemodels.Student `json:"student,omitzero" model:"belongs_to"`
	Teacher *peoplemodels.Teacher `json:"teacher,omitzero" model:"belongs_to"`
	Staff   *peoplemodels.Staff   `json:"staff,omitzero" model:"belongs_to"`
}
