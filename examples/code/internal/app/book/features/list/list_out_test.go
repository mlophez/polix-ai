package list

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	authorsqlite "github.com/mlophez/polix-ai/examples/code/internal/app/author/adapters/sqlite"
	authoryaml "github.com/mlophez/polix-ai/examples/code/internal/app/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	booksqlite "github.com/mlophez/polix-ai/examples/code/internal/app/book/adapters/sqlite"
	bookyaml "github.com/mlophez/polix-ai/examples/code/internal/app/book/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	loansqlite "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/sqlite"
	loanyaml "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/yaml"
)

// fill writes the library of the tests through the repositories of a technology: the author ana, the book b by ana,
// the book a by ana lent, and the book c by bob, who is not in the library.
// RULE: the outbound adapter of a query is tested on storage written by the adapters of the modules it reads, never on
// RULE: a fixture of its own: when their format or their schema changes, this test fails.
func fill(t *testing.T, books book.Repository, authors author.Repository, loans loan.Repository) {
	t.Helper()
	ctx := context.Background()
	anaID, err := author.NewID("ana")
	if err != nil {
		t.Fatal(err)
	}
	ana, err := author.NewAuthor(anaID, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if err := authors.Save(ctx, ana); err != nil {
		t.Fatal(err)
	}
	for _, b := range []book.Book{newBook(t, "b", "ana", "novel"), newBook(t, "a", "ana"), newBook(t, "c", "bob", "poetry")} {
		if err := books.Save(ctx, b); err != nil {
			t.Fatal(err)
		}
	}
	l, err := loans.Get(ctx, newBook(t, "a", "ana").ID)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := l.Open(at)
	if err != nil {
		t.Fatal(err)
	}
	if err := loans.Save(ctx, opened); err != nil {
		t.Fatal(err)
	}
}

// library writes the library on yaml files and returns their folder.
func library(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	fill(t, bookyaml.Repository{Dir: dir}, authoryaml.Repository{Dir: dir}, loanyaml.Repository{Dir: dir})
	return dir
}

// libraryDB writes the library on a new SQLite database, with the tables of the Schemas of book, author and loan.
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
	if err := (loansqlite.Schema{DB: db}).Create(ctx); err != nil {
		t.Fatal(err)
	}
	fill(t, booksqlite.Repository{DB: db}, authorsqlite.Repository{DB: db}, loansqlite.Repository{DB: db})
	return db
}

func newBook(t *testing.T, id, by string, tags ...string) book.Book {
	t.Helper()
	bid, err := book.NewID(id)
	if err != nil {
		t.Fatal(err)
	}
	aid, err := author.NewID(by)
	if err != nil {
		t.Fatal(err)
	}
	ts := make([]book.Tag, len(tags))
	for i, s := range tags {
		ts[i] = tag(t, s)
	}
	b, err := book.NewBook(bid, aid, ts)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Every outbound adapter of LoadBooks, one per technology, keeps exactly the books that the Match of book.Filter and
// loan.Filter keep, ordered by id, and joins the name of the author, empty when it is missing: Match is the oracle, so
// a WHERE that disagrees with it fails here.
// RULE: the outbound adapters of a query are tested against the definition of its filter, the Match of the domain, on
// RULE: every technology and on storage the adapters of the modules wrote.
func TestLoadBooksFiltersAsMatchAndJoinsTheAuthors(t *testing.T) {
	technologies := map[string]func(context.Context, Filter) ([]View, error){
		"yaml":   LoadBooksYAML(library(t)),
		"sqlite": LoadBooksSQLite(libraryDB(t)),
	}
	for name, load := range technologies {
		t.Run(name, func(t *testing.T) {
			every, err := load(context.Background(), Filter{Loan: loan.Filter{All: true}})
			if err != nil {
				t.Fatal(err)
			}
			all := loan.Filter{All: true}
			for _, f := range []Filter{
				{}, {Loan: all}, {Book: book.Filter{Tag: tag(t, "novel")}},
				{Book: book.Filter{Tag: tag(t, "poetry")}, Loan: all}, {Book: book.Filter{Tag: tag(t, "essay")}},
			} {
				var want []View
				for _, v := range every {
					if f.Book.Match(v.Tags) && f.Loan.Match(v.Status) {
						want = append(want, v)
					}
				}
				if got, err := load(context.Background(), f); err != nil || ids(got) != ids(want) {
					t.Errorf("%+v: got %q, %v, want %q", f, ids(got), err, ids(want))
				}
			}
			got := every
			if err != nil || len(got) != 3 {
				t.Fatalf("got %+v, %v", got, err)
			}
			if got[0].Author != "Ana" || got[0].Status != loan.Open || got[1].Status != loan.Closed ||
				got[2].Author != "" || len(got[1].Tags) != 1 || got[1].Tags[0].String() != "novel" ||
				len(got[0].Tags) != 0 {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestLoadBooksYAMLWithoutTheFilesOrWithABadOne(t *testing.T) {
	ctx := context.Background()
	if got, err := LoadBooksYAML(t.TempDir())(ctx, Filter{Loan: loan.Filter{All: true}}); err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, name := range []string{"books.yaml", "authors.yaml"} {
		dir := library(t)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x: ["), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadBooksYAML(dir)(ctx, Filter{}); err == nil {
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
	if _, err := LoadBooksSQLite(db)(context.Background(), Filter{}); err == nil {
		t.Fatal("no error without the tables")
	}
}
