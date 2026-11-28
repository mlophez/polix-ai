package open

import (
	"errors"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// RULE: the logic is tested with domain values, without doubles.

// at is the date of the loan in the tests.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// bookID and authorID parse their value objects, or fail the test.
func bookID(t *testing.T, s string) book.ID {
	t.Helper()
	id, err := book.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func authorID(t *testing.T, s string) author.ID {
	t.Helper()
	id, err := author.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// newBook is the book id by the author by, never saved.
func newBook(t *testing.T, id, by string) book.Book {
	t.Helper()
	b, err := book.NewBook(bookID(t, id), authorID(t, by), nil)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func newAuthor(t *testing.T, id string) author.Author {
	t.Helper()
	a, err := author.NewAuthor(authorID(t, id), id)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// closed is the loan of the book id before its first Save.
func closed(t *testing.T, id string) loan.Loan {
	t.Helper()
	l, err := loan.RehydrateLoan(bookID(t, id), loan.Closed, time.Time{}, time.Time{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestOpenReturnsTheOpenLoan(t *testing.T) {
	l := closed(t, "a")
	opened, err := Open(l, newBook(t, "a", "ana"), newAuthor(t, "ana"), at)
	if err != nil || opened.Status != loan.Open || !opened.OpenedAt.Equal(at) || l.Status != loan.Closed {
		t.Fatalf("got %+v from %+v, %v", opened, l, err)
	}
}

func TestOpenFailsOnTheRules(t *testing.T) {
	opened, _ := closed(t, "a").Open(at)
	if _, err := Open(opened, newBook(t, "a", "ana"), newAuthor(t, "ana"), at); !errors.Is(err, loan.ErrAlreadyOpen) {
		t.Errorf("already open: %v", err)
	}
	if _, err := Open(closed(t, "b"), newBook(t, "b", "ana"), newAuthor(t, "bob"), at); !errors.Is(err,
		book.ErrOtherAuthor) {
		t.Errorf("another author: %v", err)
	}
}
