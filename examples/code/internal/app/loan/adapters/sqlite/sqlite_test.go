package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// The adapter is tested against the real technology: a SQLite database in a temporary folder.

var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// open opens a new database with the table of loan.
func open(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "library.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := (Schema{DB: db}).Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

// bookID parses s, or fails the test.
func bookID(t *testing.T, s string) book.ID {
	t.Helper()
	id, err := book.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// A book never lent has its loan closed at version 0; opened, closed and saved it keeps its dates.
func TestGetSaveRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	l, err := r.Get(ctx, bookID(t, "a"))
	if err != nil || l.Status != loan.Closed || l.Version != 0 {
		t.Fatalf("never lent: %+v, %v", l, err)
	}
	opened, _ := l.Open(at)
	if err := r.Save(ctx, opened); err != nil {
		t.Fatal(err)
	}
	loaded, _ := r.Get(ctx, bookID(t, "a"))
	closed, _ := loaded.Close(at.Add(time.Hour))
	if err := r.Save(ctx, closed); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, bookID(t, "a"))
	if err != nil || got.Status != loan.Closed || !got.OpenedAt.Equal(at) || !got.ClosedAt.Equal(at.Add(time.Hour)) ||
		got.Version != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// Of two runs that lent the same book, the second to save gets a conflict, and a loan deleted since does not come
// back.
func TestSaveChecksTheVersion(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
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
	ctx := context.Background()
	db := open(t)
	if _, err := db.ExecContext(ctx, `INSERT INTO loans (book, status, version) VALUES ('a', 'late', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{DB: db}).Get(ctx, bookID(t, "a")); !errors.Is(err, loan.ErrUnknownStatus) {
		t.Fatalf("got %v, want ErrUnknownStatus", err)
	}
}
