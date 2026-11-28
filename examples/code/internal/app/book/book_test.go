package book

import (
	"errors"
	"slices"
	"testing"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
)

// id, tag and by parse their value objects, or fail the test.
func id(t *testing.T, s string) ID {
	t.Helper()
	v, err := NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func tag(t *testing.T, s string) Tag {
	t.Helper()
	v, err := NewTag(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func by(t *testing.T, s string) author.ID {
	t.Helper()
	v, err := author.NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestNewBookIsNeverSaved(t *testing.T) {
	b, err := NewBook(id(t, "a"), by(t, "ana"), []Tag{tag(t, "novel")})
	if err != nil || !slices.Equal(b.Tags, []Tag{tag(t, "novel")}) || b.Version != 0 {
		t.Fatalf("got %+v, %v", b, err)
	}
}

// Every constructor checks the invariants: an invalid book is never built. The zero value of a value object is the
// only invalid one the compiler lets through.
func TestTheInvariantsHoldAlways(t *testing.T) {
	a, ana, novel := id(t, "a"), by(t, "ana"), tag(t, "novel")
	cases := []struct {
		id      ID
		by      author.ID
		tags    []Tag
		version int
		want    error
	}{
		{ID{}, ana, nil, 1, ErrInvalidID},
		{a, author.ID{}, nil, 1, author.ErrInvalidID},
		{a, ana, []Tag{{}}, 1, ErrInvalidTag},
		{a, ana, []Tag{novel, novel}, 1, ErrRepeatedTag},
		{a, ana, nil, -1, ErrInvalidVersion},
	}
	for _, c := range cases {
		if _, err := RehydrateBook(c.id, c.by, c.tags, c.version); !errors.Is(err, c.want) {
			t.Errorf("%+v: got %v, want %v", c, err, c.want)
		}
	}
}

func TestValueObjectsParse(t *testing.T) {
	if v, err := NewID("a"); err != nil || v.String() != "a" {
		t.Errorf("NewID: %q, %v", v, err)
	}
	for _, s := range []string{"", " ", "a b", "a\x1fb"} {
		if _, err := NewID(s); !errors.Is(err, ErrInvalidID) {
			t.Errorf("NewID(%q): %v", s, err)
		}
		if _, err := NewTag(s); !errors.Is(err, ErrInvalidTag) {
			t.Errorf("NewTag(%q): %v", s, err)
		}
	}
}

// WrittenBy holds only for the author of the book.
func TestWrittenBy(t *testing.T) {
	b, _ := NewBook(id(t, "b"), by(t, "ana"), nil)
	ana, _ := author.NewAuthor(by(t, "ana"), "Ana")
	bob, _ := author.NewAuthor(by(t, "bob"), "Bob")
	if err := WrittenBy(b, ana); err != nil {
		t.Errorf("ana: %v", err)
	}
	if err := WrittenBy(b, bob); !errors.Is(err, ErrOtherAuthor) {
		t.Errorf("bob: %v", err)
	}
}

// Match keeps every book without a Tag, and only those of the Tag when one is asked.
func TestFilterMatch(t *testing.T) {
	novel, poetry := tag(t, "novel"), tag(t, "poetry")
	cases := []struct {
		f    Filter
		tags []Tag
		want bool
	}{
		{Filter{}, nil, true},
		{Filter{Tag: novel}, []Tag{poetry, novel}, true},
		{Filter{Tag: novel}, []Tag{poetry}, false},
		{Filter{Tag: novel}, nil, false},
	}
	for _, c := range cases {
		if got := c.f.Match(c.tags); got != c.want {
			t.Errorf("%+v.Match(%v) = %v, want %v", c.f, c.tags, got, c.want)
		}
	}
}
