package open

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// RULE: the inbound port is tested with a double of each thing it has injected: its Store with doubles of the
// RULE: repositories and the Kit with a fixed clock, all in memory; then on the real adapters of each technology.

// fakeLoans is a loan.Repository in memory: a book without a loan stored has it closed at version 0. Each Save returns
// the next error of conflicts first, so a test can make another run save before it.
type fakeLoans struct {
	stored    map[book.ID]loan.Loan
	saved     []loan.Loan
	conflicts []error
}

// getter is a store.Getter in memory, which returns missing for an id it does not hold.
type getter[ID comparable, T any] struct {
	m       map[ID]T
	missing error
}

// technology is the storage of one technology for the end-to-end test: the Store of the use case, and the
// repositories of books and authors that fill the library, which the use case only reads.
type technology struct {
	store   Store
	books   book.Repository
	authors author.Repository
}

func (f *fakeLoans) Get(_ context.Context, id book.ID) (loan.Loan, error) {
	if l, ok := f.stored[id]; ok {
		return l, nil
	}
	return loan.RehydrateLoan(id, loan.Closed, time.Time{}, time.Time{}, 0)
}

func (f *fakeLoans) Save(_ context.Context, l loan.Loan) error {
	if len(f.conflicts) > 0 {
		err := f.conflicts[0]
		f.conflicts = f.conflicts[1:]
		return err
	}
	f.saved = append(f.saved, l)
	return nil
}

func (f *fakeLoans) Delete(_ context.Context, id book.ID) error {
	delete(f.stored, id)
	return nil
}

func (g getter[ID, T]) Get(_ context.Context, id ID) (T, error) {
	v, ok := g.m[id]
	if !ok {
		return v, g.missing
	}
	return v, nil
}

// newIn builds the inbound port on the doubles, with the author ana and the books given, all closed but the loans
// given. Its Port records each loan it is told was opened.
func newIn(t *testing.T, books []book.Book, loans ...loan.Loan) (In, *fakeLoans, *[]loan.Loan) {
	t.Helper()
	repo := &fakeLoans{stored: map[book.ID]loan.Loan{}}
	for _, l := range loans {
		repo.stored[l.Book] = l
	}
	bs := getter[book.ID, book.Book]{m: map[book.ID]book.Book{}, missing: book.ErrNotFound}
	for _, b := range books {
		bs.m[b.ID] = b
	}
	as := getter[author.ID, author.Author]{m: map[author.ID]author.Author{authorID(t, "ana"): newAuthor(t, "ana")},
		missing: author.ErrNotFound}
	followed := &[]loan.Loan{}
	opened := func(_ context.Context, l loan.Loan) error {
		*followed = append(*followed, l)
		return nil
	}
	in := In{Store: Store{Loans: repo, Books: bs, Authors: as}, Kit: kit.Fixed(at), Port: Port{Opened: opened}}
	return in, repo, followed
}

// Run saves the open loan the logic returns, tells it to Port.Opened once saved, and returns it.
func TestRunSavesTheOpenLoanThenTellsIt(t *testing.T) {
	in, repo, followed := newIn(t, []book.Book{newBook(t, "a", "ana")})
	opened, err := in.Run(context.Background(), bookID(t, "a"))
	if err != nil || opened.Status != loan.Open {
		t.Fatalf("got %+v, %v", opened, err)
	}
	if len(repo.saved) != 1 || !repo.saved[0].OpenedAt.Equal(at) {
		t.Fatalf("saved %+v", repo.saved)
	}
	if len(*followed) != 1 || (*followed)[0].Book != opened.Book {
		t.Fatalf("followed %+v", *followed)
	}
}

// What follows a loan never undoes it: an error of Port.Opened leaves the loan open, and Run returns no error.
func TestAFailureOfWhatFollowsKeepsTheLoan(t *testing.T) {
	in, repo, _ := newIn(t, []book.Book{newBook(t, "a", "ana")})
	in.Port = Port{Opened: func(context.Context, loan.Loan) error { return errors.New("the channel is down") }}
	if l, err := in.Run(context.Background(), bookID(t, "a")); err != nil || l.Status != loan.Open ||
		len(repo.saved) != 1 {
		t.Fatalf("got %+v, %v, saved %+v", l, err, repo.saved)
	}
}

// Run returns the domain errors as they are, and saves and tells nothing on an error: the channel translates them.
func TestRunReturnsTheDomainErrors(t *testing.T) {
	open, _ := closed(t, "b").Open(at)
	in, repo, followed := newIn(t, []book.Book{newBook(t, "b", "ana"), newBook(t, "d", "bob")}, open)
	ctx := context.Background()
	for id, want := range map[string]error{"b": loan.ErrAlreadyOpen, "c": book.ErrNotFound, "d": author.ErrNotFound} {
		if _, err := in.Run(ctx, bookID(t, id)); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", id, err, want)
		}
	}
	if len(repo.saved) != 0 || len(*followed) != 0 {
		t.Fatalf("saved %+v, followed %+v", repo.saved, *followed)
	}
}

// A conflict on Save runs the command again; after store.Tries conflicts Run returns store.ErrConflict.
func TestRunRetriesAConflict(t *testing.T) {
	in, repo, _ := newIn(t, []book.Book{newBook(t, "a", "ana")})
	repo.conflicts = []error{store.ErrConflict}
	if _, err := in.Run(context.Background(), bookID(t, "a")); err != nil || len(repo.saved) != 1 {
		t.Fatalf("got %v, saved %+v", err, repo.saved)
	}
	in, repo, _ = newIn(t, []book.Book{newBook(t, "a", "ana")})
	repo.conflicts = []error{store.ErrConflict, store.ErrConflict, store.ErrConflict}
	if _, err := in.Run(context.Background(), bookID(t, "a")); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

// Command translates the result and each domain error to the CLI.
func TestCommandTranslatesToTheCLI(t *testing.T) {
	open, _ := closed(t, "b").Open(at)
	cases := []struct {
		arg, out, err string
	}{
		{"a", "a lent", ""},
		{"b", "b was already lent", ""},
		{"c", "", "no book c"},
		{"d", "", "author that does not exist"},
		{"x y", "", book.ErrInvalidID.Error()},
	}
	for _, c := range cases {
		in, _, _ := newIn(t, []book.Book{newBook(t, "a", "ana"), newBook(t, "b", "ana"), newBook(t, "d", "bob")}, open)
		cmd := Command(in)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{c.arg})
		err := cmd.ExecuteContext(context.Background())
		if c.err == "" && (err != nil || !strings.Contains(out.String(), c.out)) {
			t.Errorf("%s: printed %q, %v", c.arg, out.String(), err)
		}
		if c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: got %v, want %q", c.arg, err, c.err)
		}
	}
}

// technologies returns the storage of each technology, each on a new folder or database: the command is the same on
// every one, only the wiring changes.
func technologies(t *testing.T) map[string]technology {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "library.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	for _, create := range []func(context.Context) error{
		booksqlite.Schema{DB: db}.Create, authorsqlite.Schema{DB: db}.Create, loansqlite.Schema{DB: db}.Create,
	} {
		if err := create(ctx); err != nil {
			t.Fatal(err)
		}
	}
	yb, ya := bookyaml.Repository{Dir: dir}, authoryaml.Repository{Dir: dir}
	sb, sa := booksqlite.Repository{DB: db}, authorsqlite.Repository{DB: db}
	return map[string]technology{
		"yaml":   {store: Store{Loans: loanyaml.Repository{Dir: dir}, Books: yb, Authors: ya}, books: yb, authors: ya},
		"sqlite": {store: Store{Loans: loansqlite.Repository{DB: db}, Books: sb, Authors: sa}, books: sb, authors: sa},
	}
}

// The command runs the whole slice on the real adapters of each technology, as the composition root wires it.
func TestCommandLendsOnEveryTechnology(t *testing.T) {
	for name, tech := range technologies(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			if err := tech.authors.Save(ctx, newAuthor(t, "ana")); err != nil {
				t.Fatal(err)
			}
			if err := tech.books.Save(ctx, newBook(t, "a", "ana")); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			c := Command(In{Store: tech.store, Kit: kit.Fixed(at),
				Port: Port{Opened: func(context.Context, loan.Loan) error { return nil }}})
			c.SetOut(&out)
			c.SetArgs([]string{"a"})
			if err := c.ExecuteContext(ctx); err != nil {
				t.Fatal(err)
			}
			l, err := tech.store.Loans.Get(ctx, bookID(t, "a"))
			if err != nil || l.Status != loan.Open || !l.OpenedAt.Equal(at) || l.Version != 1 {
				t.Fatalf("got %+v, %v", l, err)
			}
			if !strings.Contains(out.String(), "a lent") {
				t.Fatalf("printed %q", out.String())
			}
		})
	}
}
