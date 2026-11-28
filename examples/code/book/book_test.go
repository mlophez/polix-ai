package book

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/mlophez/polix-ai/examples/code/author"
)

// at is a fixed date of loan: the domain never reads the clock.
var at = time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)

func TestNewBookIsAvailable(t *testing.T) {
	b, err := NewBook("a", "ana", []Tag{"novel"})
	if err != nil || b.Status != Available || !slices.Equal(b.Tags, []Tag{"novel"}) {
		t.Fatalf("got %+v, %v", b, err)
	}
}

// Every constructor checks the invariants: an invalid book is never built.
func TestTheInvariantsHoldAlways(t *testing.T) {
	cases := []struct {
		id     ID
		by     author.ID
		tags   []Tag
		status Status
		at     time.Time
		want   error
	}{
		{"", "ana", nil, Available, time.Time{}, ErrInvalidID},
		{"a b", "ana", nil, Available, time.Time{}, ErrInvalidID},
		{"a", "", nil, Available, time.Time{}, author.ErrInvalidID},
		{"a", "ana", []Tag{""}, Available, time.Time{}, ErrInvalidTag},
		{"a", "ana", []Tag{"novel", "novel"}, Available, time.Time{}, ErrRepeatedTag},
		{"a", "ana", nil, "late", time.Time{}, ErrUnknownStatus},
		{"a", "ana", nil, Lent, time.Time{}, ErrInvalidLoan},
		{"a", "ana", nil, Available, at, ErrInvalidLoan},
	}
	for _, c := range cases {
		if _, err := RehydrateBook(c.id, c.by, c.tags, c.status, c.at); !errors.Is(err, c.want) {
			t.Errorf("%q %q %v %q %v: got %v, want %v", c.id, c.by, c.tags, c.status, c.at, err, c.want)
		}
	}
	if _, err := NewBook("a", "ana", []Tag{"x y"}); !errors.Is(err, ErrInvalidTag) {
		t.Errorf("NewBook: got %v", err)
	}
}

func TestValueObjectsParse(t *testing.T) {
	if id, err := NewID("a"); err != nil || id != "a" {
		t.Errorf("NewID: %q, %v", id, err)
	}
	if _, err := NewID(" "); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewID: %v", err)
	}
	if _, err := NewTag("a b"); !errors.Is(err, ErrInvalidTag) {
		t.Errorf("NewTag: %v", err)
	}
}

// Lend returns a lent copy with the date it is given and leaves the original as it was; lending twice is a domain error.
func TestLendWorksOnACopy(t *testing.T) {
	b, _ := NewBook("a", "ana", []Tag{"novel"})
	lent, err := b.Lend(at)
	if err != nil || lent.Status != Lent || !lent.LentAt.Equal(at) || b.Status != Available || !b.LentAt.IsZero() {
		t.Fatalf("got %+v from %+v, %v", lent, b, err)
	}
	if _, err := lent.Lend(at); !errors.Is(err, ErrAlreadyLent) {
		t.Fatalf("got %v, want ErrAlreadyLent", err)
	}
}
