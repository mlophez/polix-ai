package lend

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/author"
	authorsqlite "github.com/mlophez/polix-ai/examples/code/author/adapters/sqlite"
	authoryaml "github.com/mlophez/polix-ai/examples/code/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/book"
	booksqlite "github.com/mlophez/polix-ai/examples/code/book/adapters/sqlite"
	bookyaml "github.com/mlophez/polix-ai/examples/code/book/adapters/yaml"
	"github.com/mlophez/polix-ai/internal/platform/kit"
)

// RULE: the entry is tested with a double of each thing it has injected: its Store with doubles of the repositories,
// the Kit of platform/kit with a fixed clock, and its Port, all in memory.

type fakeRepo struct {
	stored map[book.ID]book.Book
	saved  []book.Book
}

// fakeAuthors is a Getter of authors: the entry only reads them, so the double has only Get.
type fakeAuthors map[author.ID]author.Author

// fakePort records what the entry told through the Port.
type fakePort struct {
	told []book.Book
}

// technology is the storage of one technology for the end-to-end test: the Store of the use case, and the Repository
// of authors that fills the library, which the use case only reads.
type technology struct {
	store   Store
	authors author.Repository
}

func (f *fakeRepo) Get(_ context.Context, id book.ID) (book.Book, error) {
	b, ok := f.stored[id]
	if !ok {
		return book.Book{}, book.ErrNotFound
	}
	return b, nil
}

func (f *fakeRepo) Save(_ context.Context, b book.Book) error {
	f.saved = append(f.saved, b)
	return nil
}

func (f *fakeRepo) Delete(_ context.Context, id book.ID) error {
	delete(f.stored, id)
	return nil
}

func (f fakeAuthors) Get(_ context.Context, id author.ID) (author.Author, error) {
	a, ok := f[id]
	if !ok {
		return author.Author{}, author.ErrNotFound
	}
	return a, nil
}

// port returns the Port whose functions record in f.
func (f *fakePort) port() Port {
	return Port{NotifyLoan: func(_ context.Context, b book.Book) error {
		f.told = append(f.told, b)
		return nil
	}}
}

// entry builds the entry on the doubles, with the author ana and the books stored.
func entry(t *testing.T, stored ...book.Book) (In, *fakeRepo, *fakePort) {
	t.Helper()
	repo := &fakeRepo{stored: map[book.ID]book.Book{}}
	for _, b := range stored {
		repo.stored[b.ID] = b
	}
	port := &fakePort{}
	authors := fakeAuthors{"ana": newAuthor(t, "ana")}
	return In{Store: Store{Books: repo, Authors: authors}, Kit: kit.Fixed(at), Port: port.port()}, repo, port
}

// The entry stores and tells the lent copy the logic returns.
func TestInSavesAndTellsTheLentCopy(t *testing.T) {
	in, repo, port := entry(t, available(t, "a", "ana"))
	if msg, err := in.Run(context.Background(), "a"); err != nil || msg != "a lent" {
		t.Fatalf("%q, %v", msg, err)
	}
	if len(repo.saved) != 1 || repo.saved[0].Status != book.Lent || !repo.saved[0].LentAt.Equal(at) {
		t.Fatalf("saved %+v", repo.saved)
	}
	if len(port.told) != 1 || port.told[0].ID != "a" {
		t.Fatalf("told %+v", port.told)
	}
}

// The entry translates each domain error to its channel, and stores and tells nothing on an error.
func TestInTranslatesTheDomainErrors(t *testing.T) {
	lent, _ := available(t, "b", "ana").Lend(at)
	in, repo, port := entry(t, lent, available(t, "d", "bob"))
	ctx := context.Background()
	if msg, err := in.Run(ctx, "b"); err != nil || msg != "b was already lent" {
		t.Errorf("b: %q, %v", msg, err)
	}
	if _, err := in.Run(ctx, "c"); err == nil || !strings.Contains(err.Error(), "no book c") {
		t.Errorf("c: %v", err)
	}
	if _, err := in.Run(ctx, "d"); err == nil || !strings.Contains(err.Error(), "author that does not exist") {
		t.Errorf("d: %v", err)
	}
	if _, err := in.Run(ctx, "x y"); !errors.Is(err, book.ErrInvalidID) {
		t.Errorf("x y: %v", err)
	}
	if len(repo.saved) != 0 || len(port.told) != 0 {
		t.Fatalf("saved %+v, told %+v", repo.saved, port.told)
	}
}

// When the Port fails after the Save, the book stays lent, the error says it was not told, and a retry finds it
// already lent without telling it again.
func TestInSaysWhenItStoredButDidNotTell(t *testing.T) {
	in, repo, _ := entry(t, available(t, "a", "ana"))
	boom := errors.New("boom")
	in.Port.NotifyLoan = func(context.Context, book.Book) error { return boom }
	ctx := context.Background()
	_, err := in.Run(ctx, "a")
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "book a is lent but was not notified") {
		t.Fatalf("got %v", err)
	}
	if len(repo.saved) != 1 || repo.saved[0].Status != book.Lent {
		t.Fatalf("saved %+v", repo.saved)
	}
	repo.stored["a"] = repo.saved[0]
	if msg, err := in.Run(ctx, "a"); err != nil || msg != "a was already lent" {
		t.Fatalf("retry: %q, %v", msg, err)
	}
}

// technologies returns the storage of each technology, each on a new folder or database: the command is the same on
// every one, only the wiring changes.
func technologies(t *testing.T) map[string]technology {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "library.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := (booksqlite.Schema{DB: db}).Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := (authorsqlite.Schema{DB: db}).Create(context.Background()); err != nil {
		t.Fatal(err)
	}
	yamlAuthors, sqliteAuthors := authoryaml.Repository{Dir: dir}, authorsqlite.Repository{DB: db}
	return map[string]technology{
		"yaml":   {store: Store{Books: bookyaml.Repository{Dir: dir}, Authors: yamlAuthors}, authors: yamlAuthors},
		"sqlite": {store: Store{Books: booksqlite.Repository{DB: db}, Authors: sqliteAuthors}, authors: sqliteAuthors},
	}
}

// The command runs the whole slice on the real adapters of each technology, as cmd/polix would wire it.
func TestCommandLendsOnEveryTechnology(t *testing.T) {
	for name, tech := range technologies(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			if err := tech.authors.Save(ctx, newAuthor(t, "ana")); err != nil {
				t.Fatal(err)
			}
			if err := tech.store.Books.Save(ctx, available(t, "a", "ana")); err != nil {
				t.Fatal(err)
			}
			var out, notified bytes.Buffer
			c := Command(In{Store: tech.store, Kit: kit.Fixed(at), Port: Port{NotifyLoan: NotifyLoan(&notified)}})
			c.SetOut(&out)
			c.SetArgs([]string{"a"})
			if err := c.ExecuteContext(ctx); err != nil {
				t.Fatal(err)
			}
			if b, err := tech.store.Books.Get(ctx, "a"); err != nil || b.Status != book.Lent || !b.LentAt.Equal(at) {
				t.Fatalf("got %+v, %v", b, err)
			}
			if !strings.Contains(out.String(), "a lent") || notified.String() != "a lent at 2026-11-28T10:00:00Z\n" {
				t.Fatalf("printed %q, notified %q", out.String(), notified.String())
			}
		})
	}
}
