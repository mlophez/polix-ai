package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// The adapter is tested against the real technology: a SQLite database in a temporary folder.

// open opens a new database with the table of author.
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

func TestSaveGetAndDelete(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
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
	r := Repository{DB: open(t)}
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
	ctx := context.Background()
	db := open(t)
	if _, err := db.ExecContext(ctx, `INSERT INTO authors (id, name, version) VALUES ('ana', ' ', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{DB: db}).Get(ctx, ana(t).ID); !errors.Is(err, author.ErrInvalidName) {
		t.Fatalf("got %v, want ErrInvalidName", err)
	}
}
