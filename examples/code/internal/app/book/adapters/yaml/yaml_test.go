package yaml

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// The adapter is tested against the real technology: a file in a temporary folder.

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

func TestSaveThenGetRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	b := newBook(t, "a", "novel")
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
		len(got.Tags) != 1 || got.Version != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// Save writes only over the version it was loaded at: a new book twice, or a stale copy, is a conflict that writes
// nothing.
func TestSaveChecksTheVersion(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	r := Repository{Dir: dir}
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

func TestGetAndDeleteOfAMissingBook(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	id := newBook(t, "a").ID
	if _, err := r.Get(ctx, id); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Get: got %v", err)
	}
	if err := r.Delete(ctx, id); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Delete: got %v", err)
	}
}

func TestDeleteRemovesTheRow(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	b := newBook(t, "a")
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, b.ID); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("got %v after Delete", err)
	}
}

// A stored row that breaks an invariant is the error of the domain, and a file that is not yaml names the file.
func TestInvalidFiles(t *testing.T) {
	dir := t.TempDir()
	r := Repository{Dir: dir}
	id := newBook(t, "a").ID
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, fileName), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("books:\n  - id: a\n    author: ' '\n")
	if _, err := r.Get(context.Background(), id); !errors.Is(err, author.ErrInvalidID) {
		t.Fatalf("got %v, want author.ErrInvalidID", err)
	}
	write("books:\n  - id: a\n    author: ana\n    tags: ['x y']\n")
	if _, err := r.Get(context.Background(), id); !errors.Is(err, book.ErrInvalidTag) {
		t.Fatalf("got %v, want ErrInvalidTag", err)
	}
	write("books: [")
	if _, err := r.Get(context.Background(), id); err == nil {
		t.Fatal("no error for a file that is not yaml")
	}
}

// Table reads for the queries the rows Repository wrote, in their order, and none without the file.
func TestTableReadsTheRowsTheRepositoryWrote(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if rows, err := (Table{Dir: dir}).Rows(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("without the file: %+v, %v", rows, err)
	}
	for _, id := range []string{"b", "a"} {
		if err := (Repository{Dir: dir}).Save(ctx, newBook(t, id, "novel")); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := Table{Dir: dir}.Rows(ctx)
	if err != nil || len(rows) != 2 || rows[0].ID != "b" || rows[1].Tags[0] != "novel" ||
		rows[1].Author != "ana" || rows[1].Version != 1 {
		t.Fatalf("got %+v, %v", rows, err)
	}
}
