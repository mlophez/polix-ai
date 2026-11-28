package list

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/author"
	authorsqlite "github.com/mlophez/polix-ai/examples/code/author/adapters/sqlite"
	authoryaml "github.com/mlophez/polix-ai/examples/code/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/book"
	booksqlite "github.com/mlophez/polix-ai/examples/code/book/adapters/sqlite"
	bookyaml "github.com/mlophez/polix-ai/examples/code/book/adapters/yaml"
)

// fill writes the library of the tests through the repositories of a technology: the author ana, the book b by ana,
// the book a by ana lent, and the book c by bob, who is not in the library.
// RULE: the PortAdapter of a query is tested on storage written by the adapters of the modules it reads, never on a
// RULE: fixture of its own: when their format or their schema changes, this test fails.
func fill(t *testing.T, books book.Repository, authors author.Repository) {
	t.Helper()
	ctx := context.Background()
	ana, err := author.NewAuthor("ana", "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if err := authors.Save(ctx, ana); err != nil {
		t.Fatal(err)
	}
	for _, b := range []book.Book{
		newBook(t, "b", "ana", "novel"), lend(t, newBook(t, "a", "ana")), newBook(t, "c", "bob", "poetry"),
	} {
		if err := books.Save(ctx, b); err != nil {
			t.Fatal(err)
		}
	}
}

// library writes the library on yaml files and returns their folder.
func library(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	fill(t, bookyaml.Repository{Dir: dir}, authoryaml.Repository{Dir: dir})
	return dir
}

// libraryDB writes the library on a new SQLite database, with the tables of the Schemas of book and author.
func libraryDB(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "library.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := (booksqlite.Schema{DB: db}).Create(ctx); err != nil {
		t.Fatal(err)
	}
	if err := (authorsqlite.Schema{DB: db}).Create(ctx); err != nil {
		t.Fatal(err)
	}
	fill(t, booksqlite.Repository{DB: db}, authorsqlite.Repository{DB: db})
	return db
}

func newBook(t *testing.T, id book.ID, by author.ID, tags ...book.Tag) book.Book {
	t.Helper()
	b, err := book.NewBook(id, by, tags)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func lend(t *testing.T, b book.Book) book.Book {
	t.Helper()
	lent, err := b.Lend(at)
	if err != nil {
		t.Fatal(err)
	}
	return lent
}

// Every PortAdapter of LoadBooks, one per technology, filters by the Criteria, orders by id and joins the name of
// the author, empty when it is missing: the same cases on each.
func TestLoadBooksFiltersAndJoinsTheAuthors(t *testing.T) {
	technologies := map[string]func(context.Context, Criteria) ([]View, error){
		"yaml":   LoadBooksYAML(library(t)),
		"sqlite": LoadBooksSQLite(libraryDB(t)),
	}
	for name, load := range technologies {
		t.Run(name, func(t *testing.T) {
			cases := []struct {
				c    Criteria
				want string
			}{{Criteria{}, "bc"}, {Criteria{All: true}, "abc"}, {Criteria{Tag: "novel"}, "b"}, {Criteria{Tag: "poetry", All: true}, "c"}}
			for _, c := range cases {
				if got, err := load(context.Background(), c.c); err != nil || ids(got) != c.want {
					t.Errorf("%+v: got %q, %v, want %q", c.c, ids(got), err, c.want)
				}
			}
			got, err := load(context.Background(), Criteria{All: true})
			if err != nil || len(got) != 3 {
				t.Fatalf("got %+v, %v", got, err)
			}
			if got[0].Author != "Ana" || !got[0].Lent || got[1].Lent || got[2].Author != "" ||
				len(got[1].Tags) != 1 || got[1].Tags[0] != "novel" || len(got[0].Tags) != 0 {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestLoadBooksYAMLWithoutTheFilesOrWithABadOne(t *testing.T) {
	ctx := context.Background()
	if got, err := LoadBooksYAML(t.TempDir())(ctx, Criteria{All: true}); err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, name := range []string{"books.yaml", "authors.yaml"} {
		dir := library(t)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x: ["), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadBooksYAML(dir)(ctx, Criteria{}); err == nil {
			t.Errorf("no error for a %s that is not yaml", name)
		}
	}
}

// Without the tables of the Schemas the query fails: cmd/polix creates them before any use case.
func TestLoadBooksSQLiteWithoutTheTables(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := LoadBooksSQLite(db)(context.Background(), Criteria{}); err == nil {
		t.Fatal("no error without the tables")
	}
}
