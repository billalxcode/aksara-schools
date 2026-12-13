package models

import "time"

// CopyStatus is the physical state of one copy.
type CopyStatus string

const (
	CopyAvailable CopyStatus = "available"
	CopyBorrowed  CopyStatus = "borrowed"
	CopyReserved  CopyStatus = "reserved"
	CopyLost      CopyStatus = "lost"
	CopyDamaged   CopyStatus = "damaged"
	CopyRetired   CopyStatus = "retired"
)

// LibraryCopy is one physical copy of a title.
type LibraryCopy struct {
	ID        int64      `json:"id"`
	SchoolID  int64      `json:"school_id"`
	BookID    int64      `json:"book_id"`
	CopyCode  string     `json:"copy_code"`
	Status    CopyStatus `json:"status" db:",default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Book  *LibraryBook  `json:"book,omitzero" model:"belongs_to"`
	Loans []LibraryLoan `json:"loans,omitzero" model:"has_many,foreign_key=copy_id"`
}
