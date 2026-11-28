package list

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/book"
	"github.com/mlophez/polix-ai/internal/platform/kit"
)

// at is the time of the fixed Kit and of the loan of the library of the tests.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

// RULE: the entry is tested with a Port whose function records the Criteria and returns views in memory: it uses no
// RULE: repository.
func TestInAsksThePortWithTheCriteria(t *testing.T) {
	var asked []Criteria
	in := In{Kit: kit.Fixed(at), Port: Port{LoadBooks: func(_ context.Context, c Criteria) ([]View, error) {
		asked = append(asked, c)
		return views, nil
	}}}
	got, err := in.Run(context.Background(), "novel", true)
	if err != nil || ids(got) != "bac" {
		t.Fatalf("got %q, %v", ids(got), err)
	}
	if _, err := in.Run(context.Background(), "x y", false); !errors.Is(err, book.ErrInvalidTag) {
		t.Fatalf("x y: got %v", err)
	}
	if len(asked) != 1 || asked[0] != (Criteria{Tag: "novel", All: true}) {
		t.Fatalf("asked %+v", asked)
	}
}

func TestInReturnsTheErrorOfThePort(t *testing.T) {
	boom := errors.New("boom")
	in := In{Kit: kit.Fixed(at), Port: Port{LoadBooks: func(context.Context, Criteria) ([]View, error) {
		return nil, boom
	}}}
	if _, err := in.Run(context.Background(), "", true); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

// The command runs the whole slice on the real PortAdapter, over a library the adapters wrote, as cmd/polix would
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
