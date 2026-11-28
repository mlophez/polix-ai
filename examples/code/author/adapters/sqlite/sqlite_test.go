package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/author"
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

func TestSaveGetAndDelete(t *testing.T) {
	ctx := context.Background()
	r := Repository{DB: open(t)}
	for _, name := range []string{"Ana", "Ana María"} {
		a, _ := author.NewAuthor("ana", name)
		if err := r.Save(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := r.Get(ctx, "ana"); err != nil || got.Name != "Ana María" {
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
	ctx := context.Background()
	db := open(t)
	if _, err := db.ExecContext(ctx, `INSERT INTO authors (id, name) VALUES ('ana', ' ')`); err != nil {
		t.Fatal(err)
	}
	if _, err := (Repository{DB: db}).Get(ctx, "ana"); !errors.Is(err, author.ErrInvalidName) {
		t.Fatalf("got %v, want ErrInvalidName", err)
	}
}
