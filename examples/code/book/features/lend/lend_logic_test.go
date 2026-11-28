package lend

import (
	"errors"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/author"
	"github.com/mlophez/polix-ai/examples/code/book"
)

// RULE: the logic is tested with domain values, without doubles.

// at is the date of the loan in the tests.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

func available(t *testing.T, id book.ID, by author.ID) book.Book {
	t.Helper()
	b, err := book.NewBook(id, by, nil)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func newAuthor(t *testing.T, id author.ID) author.Author {
	t.Helper()
	a, err := author.NewAuthor(id, string(id))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestFinishReturnsTheDoneCopy(t *testing.T) {
	b := available(t, "a", "ana")
	lent, err := Lend(b, newAuthor(t, "ana"), at)
	if err != nil {
		t.Fatal(err)
	}
	if lent.Status != book.Lent || !lent.LentAt.Equal(at) || b.Status != book.Available {
		t.Fatalf("got %+v from %+v", lent, b)
	}
}

func TestFinishFailsOnTheRules(t *testing.T) {
	lent, _ := available(t, "a", "ana").Lend(at)
	if _, err := Lend(lent, newAuthor(t, "ana"), at); !errors.Is(err, book.ErrAlreadyLent) {
		t.Errorf("already lent: %v", err)
	}
	if _, err := Lend(available(t, "b", "ana"), newAuthor(t, "bob"), at); !errors.Is(err, book.ErrOtherAuthor) {
		t.Errorf("another author: %v", err)
	}
}
