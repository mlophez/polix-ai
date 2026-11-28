package yaml

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// The adapter is tested against the real technology: a file in a temporary folder.

var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// bookID parses s, or fails the test.
func bookID(t *testing.T, s string) book.ID {
	t.Helper()
	id, err := book.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// A book never lent has its loan closed at version 0; opened, saved and loaded again it is open at version 1.
func TestGetSaveRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	l, err := r.Get(ctx, bookID(t, "a"))
	if err != nil || l.Status != loan.Closed || l.Version != 0 {
		t.Fatalf("never lent: %+v, %v", l, err)
	}
	opened, _ := l.Open(at)
	if err := r.Save(ctx, opened); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, bookID(t, "a"))
	if err != nil || got.Status != loan.Open || !got.OpenedAt.Equal(at) || got.Version != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// Of two runs that lent the same book, the second to save gets a conflict, and a loan deleted since does not come
// back.
func TestSaveChecksTheVersion(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	l, _ := r.Get(ctx, bookID(t, "a"))
	opened, _ := l.Open(at)
	if err := r.Save(ctx, opened); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, opened); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("lent twice: %v", err)
	}
	loaded, _ := r.Get(ctx, bookID(t, "a"))
	if err := r.Delete(ctx, bookID(t, "a")); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("deleted since it was loaded: %v", err)
	}
	if err := r.Delete(ctx, bookID(t, "a")); !errors.Is(err, loan.ErrNotFound) {
		t.Fatalf("Delete twice: %v", err)
	}
	if other, err := r.Get(ctx, bookID(t, "b")); err != nil || other.Status != loan.Closed || other.Version != 0 {
		t.Fatalf("a book never lent: %+v, %v", other, err)
	}
}

// A stored row that breaks an invariant is the error of the domain.
func TestAnInvalidRowIsTheDomainError(t *testing.T) {
	dir := t.TempDir()
	data := []byte("loans:\n  - book: a\n    status: open\n    version: 1\n")
	if err := os.WriteFile(filepath.Join(dir, fileName), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{Dir: dir}).Get(context.Background(), bookID(t, "a")); !errors.Is(err, loan.ErrInvalidDates) {
		t.Fatalf("got %v, want ErrInvalidDates", err)
	}
}
