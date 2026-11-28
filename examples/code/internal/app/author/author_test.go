package author

import (
	"errors"
	"testing"
)

// id parses s, or fails the test.
func id(t *testing.T, s string) ID {
	t.Helper()
	i, err := NewID(s)
	if err != nil {
		t.Fatal(err)
	}
	return i
}

func TestNewAuthorTrimsTheName(t *testing.T) {
	a, err := NewAuthor(id(t, "ana"), "  Ana  ")
	if err != nil || a.Name != "Ana" || a.Version != 0 || a.ID.String() != "ana" {
		t.Fatalf("got %+v, %v", a, err)
	}
}

// Every constructor checks the invariants: an invalid author is never built.
func TestTheInvariantsHoldAlways(t *testing.T) {
	if _, err := RehydrateAuthor(ID{}, "Ana", 1); !errors.Is(err, ErrInvalidID) {
		t.Errorf("id: %v", err)
	}
	if _, err := RehydrateAuthor(id(t, "ana"), " ", 1); !errors.Is(err, ErrInvalidName) {
		t.Errorf("name: %v", err)
	}
	if _, err := RehydrateAuthor(id(t, "ana"), "Ana", -1); !errors.Is(err, ErrInvalidVersion) {
		t.Errorf("version: %v", err)
	}
	for _, s := range []string{"", "x y", "a\x1fb", "a b"} {
		if _, err := NewID(s); !errors.Is(err, ErrInvalidID) {
			t.Errorf("NewID(%q): %v", s, err)
		}
	}
}
