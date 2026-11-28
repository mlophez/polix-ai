package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/book"
)

// The adapter is tested against the real technology: a SQLite database in a temporary folder.

// open opens a new database with the tables of book.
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

func TestSaveThenGetRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	b, _ := book.NewBook("a", "ana", []book.Tag{"poetry", "novel"})
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	lent, _ := b.Lend(at)
	if err := r.Save(ctx, lent); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, "a")
	if err != nil || got.Status != book.Lent || !got.LentAt.Equal(at) || got.Author != "ana" ||
		!slices.Equal(got.Tags, []book.Tag{"poetry", "novel"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// Save replaces the tags of the book, never adds to them.
func TestSaveReplacesTheTags(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	for _, tags := range [][]book.Tag{{"novel", "poetry"}, {"essay"}} {
		b, _ := book.RehydrateBook("a", "ana", tags, book.Available, time.Time{})
		if err := r.Save(ctx, b); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := r.Get(ctx, "a"); err != nil || !slices.Equal(got.Tags, []book.Tag{"essay"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestGetAndDeleteOfAMissingBook(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	if _, err := r.Get(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Get: got %v", err)
	}
	if err := r.Delete(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Delete: got %v", err)
	}
}

func TestDeleteRemovesTheBookAndItsTags(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	r := Repository{DB: db}
	b, _ := book.NewBook("a", "ana", []book.Tag{"novel"})
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("got %v after Delete", err)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM book_tags`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d tags left, %v", n, err)
	}
}

// A stored row that breaks an invariant is the error of the domain.
func TestAnInvalidRowIsTheDomainError(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	if _, err := db.ExecContext(ctx, `INSERT INTO books (id, author, status) VALUES ('a', 'ana', 'late')`); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{DB: db}).Get(ctx, "a"); !errors.Is(err, book.ErrUnknownStatus) {
		t.Fatalf("got %v, want ErrUnknownStatus", err)
	}
}
