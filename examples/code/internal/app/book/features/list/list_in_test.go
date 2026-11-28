package list

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

// at is the time of the fixed Kit and of the loan of the library of the tests.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// ids renders the ids of the views, in their order.
func ids(vs []View) string {
	var b strings.Builder
	for _, v := range vs {
		b.WriteString(v.ID.String())
	}
	return b.String()
}

// tag parses s, or fails the test.
func tag(t *testing.T, s string) book.Tag {
	t.Helper()
	v, err := book.NewTag(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// view is the view of the book id, or fails the test.
func view(t *testing.T, id, author string, status loan.Status, tags ...string) View {
	t.Helper()
	v, err := toView(id, author, tags, string(status))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// RULE: the inbound port is tested with a Port whose function records the Filter and returns views in memory: it uses
// RULE: no repository.
func TestInAsksThePortWithTheFilter(t *testing.T) {
	var asked []Filter
	views := []View{view(t, "b", "Ana", loan.Closed), view(t, "a", "", loan.Open)}
	in := In{Kit: kit.Fixed(at), Port: Port{LoadBooks: func(_ context.Context, f Filter) ([]View, error) {
		asked = append(asked, f)
		return views, nil
	}}}
	got, err := in.Run(context.Background(), "novel", true)
	if err != nil || ids(got) != "ba" {
		t.Fatalf("got %q, %v", ids(got), err)
	}
	if _, err := in.Run(context.Background(), "x y", false); !errors.Is(err, book.ErrInvalidTag) {
		t.Fatalf("x y: got %v", err)
	}
	if len(asked) != 1 || asked[0] != (Filter{Book: book.Filter{Tag: tag(t, "novel")}, Loan: loan.Filter{All: true}}) {
		t.Fatalf("asked %+v", asked)
	}
}

func TestInReturnsTheErrorOfThePort(t *testing.T) {
	boom := errors.New("boom")
	in := In{Kit: kit.Fixed(at), Port: Port{LoadBooks: func(context.Context, Filter) ([]View, error) {
		return nil, boom
	}}}
	if _, err := in.Run(context.Background(), "", true); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

// The command runs the whole slice on the real outbound adapter, over a library the adapters wrote, as cmd/polix would
// wire it.
func TestCommandPrintsTheBooks(t *testing.T) {
	c := Command(In{Kit: kit.Fixed(at), Port: Port{LoadBooks: LoadBooksYAML(library(t))}})
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs([]string{"--all"})
	if err := c.ExecuteContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[x] a by Ana", "[ ] b by Ana (novel)", "[ ] c (poetry)", "3 books"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in %q", want, out.String())
		}
	}
}

// line marks the status, and shows the author and the tags only when there are.
func TestLineMarksTheStatusTheAuthorAndTheTags(t *testing.T) {
	for want, v := range map[string]View{
		"[ ] b by Ana (novel)":  view(t, "b", "Ana", loan.Closed, "novel"),
		"[x] a":                 view(t, "a", "", loan.Open),
		"[ ] c (novel, poetry)": view(t, "c", "", loan.Closed, "novel", "poetry"),
	} {
		if got := line(v); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
