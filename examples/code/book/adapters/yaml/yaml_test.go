package yaml

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/book"
)

// The adapter is tested against the real technology: a file in a temporary folder.

func TestSaveThenGetRoundTrips(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	b, _ := book.NewBook("a", "ana", []book.Tag{"novel"})
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	lent, _ := b.Lend(at)
	if err := r.Save(ctx, lent); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, "a")
	if err != nil || got.Status != book.Lent || !got.LentAt.Equal(at) || got.Author != "ana" || len(got.Tags) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestGetAndDeleteOfAMissingBook(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	if _, err := r.Get(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Get: got %v", err)
	}
	if err := r.Delete(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("Delete: got %v", err)
	}
}

func TestDeleteRemovesTheRow(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	b, _ := book.NewBook("a", "ana", nil)
	if err := r.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, "a"); !errors.Is(err, book.ErrNotFound) {
		t.Fatalf("got %v after Delete", err)
	}
}

// A stored row that breaks an invariant is the error of the domain, and a file that is not yaml names the file.
func TestInvalidFiles(t *testing.T) {
	dir := t.TempDir()
	r := Repository{Dir: dir}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, fileName), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("books:\n  - id: a\n    author: ana\n    status: late\n")
	if _, err := r.Get(context.Background(), "a"); !errors.Is(err, book.ErrUnknownStatus) {
		t.Fatalf("got %v, want ErrUnknownStatus", err)
	}
	write("books: [")
	if _, err := r.Get(context.Background(), "a"); err == nil {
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
	for _, id := range []book.ID{"b", "a"} {
		b, _ := book.NewBook(id, "ana", []book.Tag{"novel"})
		if err := (Repository{Dir: dir}).Save(ctx, b); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := Table{Dir: dir}.Rows(ctx)
	if err != nil || len(rows) != 2 || rows[0].ID != "b" || rows[1].Status != string(book.Available) || rows[1].Author != "ana" {
		t.Fatalf("got %+v, %v", rows, err)
	}
}
