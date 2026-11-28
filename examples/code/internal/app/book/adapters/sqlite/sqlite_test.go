package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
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

// newBook is a book never saved, by ana, with the tags given, or the test fails.
func newBook(t *testing.T, id string, tags ...string) book.Book {
	t.Helper()
	bid, err := book.NewID(id)
	if err != nil {
		t.Fatal(err)
	}
	ana, err := author.NewID("ana")
	if err != nil {
		t.Fatal(err)
	}
	ts := make([]book.Tag, len(tags))
	for i, s := range tags {
		if ts[i], err = book.NewTag(s); err != nil {
			t.Fatal(err)
		}
	}
	b, err := book.NewBook(bid, ana, ts)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// strs renders tags as their text.
func strs(tags []book.Tag) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.String()
	}
	return out
}

func TestSaveThenGetRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	b := newBook(t, "a", "poetry", "novel")
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	loaded, err := r.Get(ctx, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, b.ID)
	if err != nil || got.Author.String() != "ana" ||
		len(got.Tags) != 2 || strs(got.Tags)[0] != "poetry" || got.Version != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// Save writes only over the version it was loaded at: a new book twice, or a stale copy, is a conflict that rolls
// back.
func TestSaveChecksTheVersion(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	r := Repository{DB: db}
	b := newBook(t, "a")
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, b); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("new twice: %v", err)
	}
	loaded, _ := r.Get(ctx, b.ID)
	if err := r.Save(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	if err := r.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("deleted since it was loaded: %v", err)
	}
	if _, err := r.Get(ctx, b.ID); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("a deleted book came back: %v", err)
	}
}

// Save replaces the tags of the book, never adds to them.
func TestSaveReplacesTheTags(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	if err := r.Save(ctx, newBook(t, "a", "novel", "poetry")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.DB.ExecContext(ctx, `DELETE FROM book_tags`); err != nil {
		t.Fatal(err)
	}
	loaded, _ := r.Get(ctx, newBook(t, "a").ID)
	if err := r.Save(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Get(ctx, loaded.ID); err != nil || len(got.Tags) != 0 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestGetAndDeleteOfAMissingBook(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	id := newBook(t, "z").ID
	if _, err := r.Get(ctx, id); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Get: got %v", err)
	}
	if err := r.Delete(ctx, id); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Delete: got %v", err)
	}
}

func TestDeleteRemovesTheBookAndItsTags(t *testing.T) {
	ctx := context.Background()
	db := open(t)
	r := Repository{DB: db}
	b := newBook(t, "a", "novel")
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, b.ID); !errors.Is(err, book.ErrNotFound) {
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
	if _, err := db.ExecContext(ctx, `INSERT INTO books (id, author, version) VALUES ('a', ' ', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{DB: db}).Get(ctx, newBook(t, "a").ID); !errors.Is(err, author.ErrInvalidID) {
		t.Fatalf("got %v, want author.ErrInvalidID", err)
	}
}
