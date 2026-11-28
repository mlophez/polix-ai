package main

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

// The composition root is tested end to end: the whole process, a command and the use case that follows it, on the
// adapters of every technology.

// flaky is the output of the tests: it fails the first fails writes of a notice, then records them.
type flaky struct {
	bytes.Buffer
	fails int
}

var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// seed writes the author ana and her book a, never lent, through the repositories of lib.
func seed(t *testing.T, lib library) {
	t.Helper()
	ctx := context.Background()
	ana, err := author.NewID("ana")
	if err != nil {
		t.Fatal(err)
	}
	a, err := author.NewAuthor(ana, "Ana")
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.authors.Save(ctx, a); err != nil {
		t.Fatal(err)
	}
	id, err := book.NewID("a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := book.NewBook(id, ana, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.books.Save(ctx, b); err != nil {
		t.Fatal(err)
	}
}

// libraries opens a new library on each technology.
func libraries(t *testing.T) map[string]library {
	t.Helper()
	out := map[string]library{}
	for name, path := range map[string]string{"yaml": "", "sqlite": filepath.Join(t.TempDir(), "library.db")} {
		lib, closeLib, err := open(context.Background(), path, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = closeLib() })
		out[name] = lib
	}
	return out
}

// execute runs the command args of the library lib and returns what it printed.
func execute(t *testing.T, lib library, out *flaky, args ...string) error {
	t.Helper()
	c := root(lib, kit.Fixed(at), out)
	c.SetArgs(args)
	c.SetOut(out)
	c.SetErr(out)
	return c.ExecuteContext(context.Background())
}

func (f *flaky) Write(p []byte) (int, error) {
	if strings.Contains(string(p), " lent at ") && f.fails > 0 {
		f.fails--
		return 0, errors.New("the channel of the notices is down")
	}
	return f.Buffer.Write(p)
}

// Lending a book stores it lent, then NotifyLoan, which follows it, tells it once.
func TestLendThenNotifyOnEveryTechnology(t *testing.T) {
	for name, lib := range libraries(t) {
		t.Run(name, func(t *testing.T) {
			seed(t, lib)
			out := &flaky{}
			if err := execute(t, lib, out, "lend", "a"); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), "a lent") ||
				strings.Count(out.String(), "a lent at 2026-11-28T10:00:00Z") != 1 {
				t.Fatalf("printed %q", out.String())
			}
		})
	}
}

// A notice that fails does not undo the loan: the command succeeds, the book stays lent, and nothing tells it again.
func TestAFailedNoticeKeepsTheLoan(t *testing.T) {
	for name, lib := range libraries(t) {
		t.Run(name, func(t *testing.T) {
			seed(t, lib)
			out := &flaky{fails: 1}
			if err := execute(t, lib, out, "lend", "a"); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), " lent at ") {
				t.Fatalf("told while the channel was down: %q", out.String())
			}
			id, _ := book.NewID("a")
			if l, err := lib.loans.Get(context.Background(), id); err != nil || l.Status != loan.Open {
				t.Fatalf("got %+v, %v", l, err)
			}
		})
	}
}

// run opens the technology the environment asks for: the yaml files of LIBRARY_DIR here.
func TestRunOnTheFolderOfTheEnvironment(t *testing.T) {
	dir := t.TempDir()
	lib, _, err := open(context.Background(), "", dir)
	if err != nil {
		t.Fatal(err)
	}
	seed(t, lib)
	var out bytes.Buffer
	env := map[string]string{"LIBRARY_DIR": dir}
	if err := run(context.Background(), []string{"list"}, &out, func(k string) string { return env[k] }); err != nil ||
		!strings.Contains(out.String(), "[ ] a by Ana") {
		t.Fatalf("printed %q, %v", out.String(), err)
	}
}

// A book lent and returned is in the library again: list shows it, and lending it again opens its loan again.
func TestLendReturnAndLendAgain(t *testing.T) {
	for name, lib := range libraries(t) {
		t.Run(name, func(t *testing.T) {
			seed(t, lib)
			out := &flaky{}
			for _, args := range [][]string{{"lend", "a"}, {"return", "a"}, {"list"}, {"return", "a"}, {"lend", "a"}} {
				if err := execute(t, lib, out, args...); err != nil {
					t.Fatalf("%v: %v", args, err)
				}
			}
			for _, want := range []string{"a returned", "[ ] a by Ana", "a was not lent"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("no %q in %q", want, out.String())
				}
			}
			id, _ := book.NewID("a")
			if l, err := lib.loans.Get(context.Background(), id); err != nil || l.Status != loan.Open || l.Version != 3 {
				t.Fatalf("got %+v, %v", l, err)
			}
		})
	}
}
