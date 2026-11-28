package author

import (
	"errors"
	"testing"
)

func TestNewAuthorTrimsTheName(t *testing.T) {
	a, err := NewAuthor("ana", "  Ana  ")
	if err != nil || a.Name != "Ana" {
		t.Fatalf("got %+v, %v", a, err)
	}
}

// Every constructor checks the invariants: an invalid author is never built.
func TestTheInvariantsHoldAlways(t *testing.T) {
	if _, err := RehydrateAuthor("a b", "Ana"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("id: %v", err)
	}
	if _, err := RehydrateAuthor("ana", " "); !errors.Is(err, ErrInvalidName) {
		t.Errorf("name: %v", err)
	}
	if _, err := NewAuthor("", "Ana"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewAuthor: %v", err)
	}
	if _, err := NewID("x y"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("NewID: %v", err)
	}
}
