package loan

import (
	"errors"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
)

// at and later are fixed dates: the domain never reads the clock.
var (
	at    = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	later = at.Add(24 * time.Hour)
)

// fresh is the loan of the book a before its first Save, or the test fails.
func fresh(t *testing.T) Loan {
	t.Helper()
	b, err := book.NewID("a")
	if err != nil {
		t.Fatal(err)
	}
	l, err := RehydrateLoan(b, Closed, time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A loan opens, closes and opens again, each time on a copy; opening twice or closing a closed loan is a domain error.
func TestALoanOpensClosesAndOpensAgain(t *testing.T) {
	l := fresh(t)
	opened, err := l.Open(at)
	if err != nil || opened.Status != Open || !opened.OpenedAt.Equal(at) || l.Status != Closed {
		t.Fatalf("open: %+v from %+v, %v", opened, l, err)
	}
	if _, err := opened.Open(at); !errors.Is(err, ErrAlreadyOpen) {
		t.Fatalf("open twice: %v", err)
	}
	if _, err := opened.Close(at.Add(-time.Hour)); !errors.Is(err, ErrCloseBeforeOpen) {
		t.Fatalf("close before: %v", err)
	}
	closed, err := opened.Close(later)
	if err != nil || closed.Status != Closed || !closed.ClosedAt.Equal(later) {
		t.Fatalf("close: %+v, %v", closed, err)
	}
	if _, err := closed.Close(later); !errors.Is(err, ErrNotOpen) {
		t.Fatalf("close twice: %v", err)
	}
	again, err := closed.Open(later)
	if err != nil || again.Status != Open || !again.ClosedAt.IsZero() {
		t.Fatalf("open again: %+v, %v", again, err)
	}
}

// Every constructor checks the invariants: an invalid loan is never built.
func TestTheInvariantsHoldAlways(t *testing.T) {
	b := fresh(t).Book
	cases := []struct {
		book           book.ID
		status         Status
		opened, closed time.Time
		version        int
		want           error
	}{
		{book.ID{}, Closed, time.Time{}, time.Time{}, 0, book.ErrInvalidID},
		{b, "late", time.Time{}, time.Time{}, 0, ErrUnknownStatus},
		{b, Open, time.Time{}, time.Time{}, 1, ErrInvalidDates},
		{b, Open, at, later, 1, ErrInvalidDates},
		{b, Closed, at, time.Time{}, 1, ErrInvalidDates},
		{b, Closed, later, at, 1, ErrInvalidDates},
		{b, Closed, time.Time{}, time.Time{}, -1, ErrInvalidVersion},
	}
	for _, c := range cases {
		if _, err := RehydrateLoan(c.book, c.status, c.opened, c.closed, c.version); !errors.Is(err, c.want) {
			t.Errorf("%+v: got %v, want %v", c, err, c.want)
		}
	}
	if s, err := ParseStatus("open"); err != nil || s != Open {
		t.Errorf("ParseStatus: %q, %v", s, err)
	}
}

// Match keeps the closed loans, and the open ones too with All.
func TestFilterMatch(t *testing.T) {
	if !(Filter{}).Match(Closed) || (Filter{}).Match(Open) || !(Filter{All: true}).Match(Open) {
		t.Fatal("Filter.Match does not keep the closed loans, and the open ones only with All")
	}
}
