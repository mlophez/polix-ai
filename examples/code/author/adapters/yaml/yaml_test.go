package yaml

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mlophez/polix-ai/examples/code/author"
)

// The adapter is tested against the real technology: a file in a temporary folder.

func TestSaveGetDelete(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	a, _ := author.NewAuthor("ana", "Ana")
	if err := r.Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Get(ctx, "ana"); err != nil || got != a {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := r.Delete(ctx, "ana"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, "ana"); !errors.Is(err, author.ErrNotFound) {
		t.Fatalf("got %v after Delete", err)
	}
	if err := r.Delete(ctx, "ana"); !errors.Is(err, author.ErrNotFound) {
		t.Fatalf("Delete twice: %v", err)
	}
}

// A stored row that breaks an invariant is the error of the domain.
func TestAnInvalidRowIsTheDomainError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("authors:\n  - id: ana\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{Dir: dir}).Get(context.Background(), "ana"); !errors.Is(err, author.ErrInvalidName) {
		t.Fatalf("got %v, want ErrInvalidName", err)
	}
}

// Table reads for the queries the rows Repository wrote, and none without the file.
func TestTableReadsTheRowsTheRepositoryWrote(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if rows, err := (Table{Dir: dir}).Rows(ctx); err != nil || len(rows) != 0 {
		t.Fatalf("without the file: %+v, %v", rows, err)
	}
	a, _ := author.NewAuthor("ana", "Ana")
	if err := (Repository{Dir: dir}).Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	rows, err := Table{Dir: dir}.Rows(ctx)
	if err != nil || len(rows) != 1 || rows[0] != (Row{ID: "ana", Name: "Ana"}) {
		t.Fatalf("got %+v, %v", rows, err)
	}
}
