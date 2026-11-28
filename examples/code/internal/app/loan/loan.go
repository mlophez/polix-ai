// Package loan is the circulation of the books of the reference module: whether each book is lent, since when, and
// when it came back. It is its own aggregate, apart from the catalog (book.Book), because its invariant, a book has at
// most one open loan, needs no field of the catalog, and it changes often and on its own: lending a book never
// conflicts with an edit of its tags. Its identity is the book: there is one Loan per book, closed until it is first
// lent, opened by each loan and closed by each return. It keeps no history of past loans: that would be another
// concept.
package loan

import (
	"errors"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
)

// Loan is the aggregate root: the circulation of one book. It is always valid: it is built only by RehydrateLoan,
// which checks its invariants, and it changes only through its operations, Open and Close, which return a valid copy
// or a domain error. A book that was never lent has its Loan too, closed and at version 0: the repository gives it
// when nothing is stored, so a Loan is never created by a use case.
// RULE: an aggregate holds the invariants that must hold at once, and nothing else: its boundary is the
// RULE: transaction of one command. What changes apart, or for other reasons, is another aggregate.
type Loan struct {
	Book     book.ID   // its identity: the book it circulates
	Status   Status    // open while the book is lent, closed otherwise
	OpenedAt time.Time // when the last loan opened: zero until the first loan
	ClosedAt time.Time // when the last loan closed: zero while open and until the first return
	Version  int       // how many times it was saved: 0 until the first Save
}

// Status is whether a Loan is open. Only ParseStatus turns a stored text into one.
type Status string

// The statuses of a Loan.
const (
	Closed Status = "closed" // the book is in the library
	Open   Status = "open"   // the book is lent
)

// The domain errors, one per business rule that can fail. The inbound adapter translates them to its channel.
var (
	ErrAlreadyOpen     = errors.New("the book is already lent")
	ErrNotOpen         = errors.New("the book is not lent")
	ErrCloseBeforeOpen = errors.New("a loan closes after it opened")
	ErrNotFound        = errors.New("the book has no loan stored")
	ErrUnknownStatus   = errors.New("the status of a loan is open or closed")
	ErrInvalidDates    = errors.New("an open loan has its date of opening and no date of closing")
	ErrInvalidVersion  = errors.New("the version of a loan is not negative")
)

// ParseStatus parses a stored text into a Status, or ErrUnknownStatus.
func ParseStatus(s string) (Status, error) {
	switch Status(s) {
	case Closed, Open:
		return Status(s), nil
	}
	return "", ErrUnknownStatus
}

// RehydrateLoan rebuilds the loan of the book b as it was stored, or as it is before its first Save: closed, without
// dates, at version 0. Only the adapters call it; it checks the invariants.
func RehydrateLoan(b book.ID, status Status, openedAt, closedAt time.Time, version int) (Loan, error) {
	return validate(Loan{Book: b, Status: status, OpenedAt: openedAt, ClosedAt: closedAt, Version: version})
}

// Open lends the book at the time at, on a copy: ErrAlreadyOpen when it is lent. The date comes as a parameter: the
// domain never reads the clock.
// RULE: an operation returns a valid copy or a domain error, and never changes its receiver.
// RULE: the domain does no I/O and never reads the clock: the time comes as a parameter.
func (l Loan) Open(at time.Time) (Loan, error) {
	if l.Status == Open {
		return l, ErrAlreadyOpen
	}
	l.Status, l.OpenedAt, l.ClosedAt = Open, at, time.Time{}
	return validate(l)
}

// Close returns the book at the time at, on a copy: ErrNotOpen when it is not lent, ErrCloseBeforeOpen when at is
// before it was lent.
func (l Loan) Close(at time.Time) (Loan, error) {
	if l.Status != Open {
		return l, ErrNotOpen
	}
	if at.Before(l.OpenedAt) {
		return l, ErrCloseBeforeOpen
	}
	l.Status, l.ClosedAt = Closed, at
	return validate(l)
}

// validate checks the invariants, which hold always: a book, a known status, an open loan with its date of opening
// and none of closing, a closed one either never opened (no dates) or closed after it opened, and a version that is
// not negative.
// RULE: validate checks every invariant, and every constructor and operation ends calling it.
func validate(l Loan) (Loan, error) {
	if l.Book == (book.ID{}) {
		return Loan{}, book.ErrInvalidID
	}
	if _, err := ParseStatus(string(l.Status)); err != nil {
		return Loan{}, err
	}
	never := l.OpenedAt.IsZero() && l.ClosedAt.IsZero()
	returned := !l.OpenedAt.IsZero() && !l.ClosedAt.IsZero() && !l.ClosedAt.Before(l.OpenedAt)
	if l.Status == Open && (l.OpenedAt.IsZero() || !l.ClosedAt.IsZero()) || l.Status == Closed && !never && !returned {
		return Loan{}, ErrInvalidDates
	}
	if l.Version < 0 {
		return Loan{}, ErrInvalidVersion
	}
	return l, nil
}
