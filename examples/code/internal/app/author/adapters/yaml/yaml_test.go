package yaml

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// The adapter is tested against the real technology: a file in a temporary folder.

// ana is the author ana, never saved, or the test fails.
func ana(t *testing.T) author.Author {
	t.Helper()
	id, err := author.NewID("ana")
	if err != nil {
		t.Fatal(err)
	}
	a, err := author.NewAuthor(id, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestSaveGetDelete(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	a := ana(t)
	if err := r.Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	if got, err := r.Get(ctx, a.ID); err != nil || got.Name != "Ana" || got.Version != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := r.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, a.ID); !errors.Is(err, author.ErrNotFound) {
		t.Fatalf("got %v after Delete", err)
	}
	if err := r.Delete(ctx, a.ID); !errors.Is(err, author.ErrNotFound) {
		t.Fatalf("Delete twice: %v", err)
	}
}

// Save writes only over the version it was loaded at: a new author twice, or a stale copy, is a conflict.
func TestSaveChecksTheVersion(t *testing.T) {
	ctx := context.Background()
	r := Repository{Dir: t.TempDir()}
	a := ana(t)
	if err := r.Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, a); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("new twice: %v", err)
	}
	loaded, _ := r.Get(ctx, a.ID)
	if err := r.Save(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	if err := r.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, loaded); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("deleted since it was loaded: %v", err)
	}
	if _, err := r.Get(ctx, a.ID); !errors.Is(err, author.ErrNotFound) {
		t.Fatalf("a deleted author came back: %v", err)
	}
}

// A stored row that breaks an invariant is the error of the domain.
func TestAnInvalidRowIsTheDomainError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("authors:\n  - id: ana\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{Dir: dir}).Get(context.Background(), ana(t).ID); !errors.Is(err, author.ErrInvalidName) {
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
	if err := (Repository{Dir: dir}).Save(ctx, ana(t)); err != nil {
		t.Fatal(err)
	}
	rows, err := Table{Dir: dir}.Rows(ctx)
	if err != nil || len(rows) != 1 || rows[0] != (Row{ID: "ana", Name: "Ana", Version: 1}) {
		t.Fatalf("got %+v, %v", rows, err)
	}
}
