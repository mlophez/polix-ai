package close

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	loanyaml "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// bookID parses s, or fails the test.
func bookID(t *testing.T, s string) book.ID {
	t.Helper()
	id, err := book.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// lend opens the loan of the book id in the repository r, an hour before at.
func lend(t *testing.T, r loan.Repository, id string) {
	t.Helper()
	ctx := context.Background()
	l, err := r.Get(ctx, bookID(t, id))
	if err != nil {
		t.Fatal(err)
	}
	opened, err := l.Open(at.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Save(ctx, opened); err != nil {
		t.Fatal(err)
	}
}

// The command closes the loan of a lent book on the real adapter, and tells a book that is not lent without failing.
func TestCommandReturnsTheBook(t *testing.T) {
	r := loanyaml.Repository{Dir: t.TempDir()}
	lend(t, r, "a")
	for arg, want := range map[string]string{"a": "a returned", "b": "b was not lent"} {
		var out bytes.Buffer
		c := Command(In{Store: Store{Loans: r}, Kit: kit.Fixed(at)})
		c.SetOut(&out)
		c.SetArgs([]string{arg})
		if err := c.ExecuteContext(context.Background()); err != nil || !strings.Contains(out.String(), want) {
			t.Errorf("%s: printed %q, %v", arg, out.String(), err)
		}
	}
	l, err := r.Get(context.Background(), bookID(t, "a"))
	if err != nil || l.Status != loan.Closed || !l.ClosedAt.Equal(at) || l.Version != 2 {
		t.Fatalf("got %+v, %v", l, err)
	}
}

// Run returns the domain error of a loan that is not open as it is.
func TestRunReturnsTheDomainErrors(t *testing.T) {
	in := In{Store: Store{Loans: loanyaml.Repository{Dir: t.TempDir()}}, Kit: kit.Fixed(at)}
	if _, err := in.Run(context.Background(), bookID(t, "a")); !errors.Is(err, loan.ErrNotOpen) {
		t.Fatalf("got %v", err)
	}
}
