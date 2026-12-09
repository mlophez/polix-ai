package store

import (
	"context"
	"errors"
	"testing"
)

// memory is a Repository of strings by int in memory, to show what implements the contract.
type memory map[int]string

// steps records the steps Update runs, and saves with the errors it is given, one per Save.
type steps struct {
	ran   []string
	saves []error
}

var errNotFound = errors.New("not found")

func (m memory) Get(_ context.Context, id int) (string, error) {
	v, ok := m[id]
	if !ok {
		return "", errNotFound
	}
	return v, nil
}

func (m memory) Save(_ context.Context, v string) error {
	m[len(m)] = v
	return nil
}

func (m memory) Delete(_ context.Context, id int) error {
	if _, ok := m[id]; !ok {
		return errNotFound
	}
	delete(m, id)
	return nil
}

// A Repository is a Getter: a use case that only reads takes it as one, and cannot write through it.
func TestARepositoryIsAGetter(t *testing.T) {
	var r Repository[int, string] = memory{}
	var g Getter[int, string] = r
	if err := r.Save(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if v, err := g.Get(context.Background(), 0); err != nil || v != "a" {
		t.Fatalf("got %q, %v", v, err)
	}
}

func (s *steps) load(context.Context) (int, error) {
	s.ran = append(s.ran, "load")
	return len(s.ran), nil
}

func (s *steps) decide(n int) (int, error) {
	s.ran = append(s.ran, "decide")
	return n * 10, nil
}

func (s *steps) save(context.Context, int) error {
	s.ran = append(s.ran, "save")
	err := s.saves[0]
	s.saves = s.saves[1:]
	return err
}

// Update runs load, decide and save in this order, and returns what it saved.
func TestUpdateLoadsDecidesAndSaves(t *testing.T) {
	s := &steps{saves: []error{nil}}
	got, err := Update(context.Background(), s.load, s.decide, s.save)
	if err != nil || got != 10 || len(s.ran) != 3 || s.ran[2] != "save" {
		t.Fatalf("got %d, %v, ran %v", got, err, s.ran)
	}
}

// A conflict runs the three steps again on what is stored now; after Tries conflicts Update gives up.
func TestUpdateRetriesAConflict(t *testing.T) {
	s := &steps{saves: []error{ErrConflict, nil}}
	if got, err := Update(context.Background(), s.load, s.decide, s.save); err != nil || got != 40 || len(s.ran) != 6 {
		t.Fatalf("got %d, %v, ran %v", got, err, s.ran)
	}
	s = &steps{saves: []error{ErrConflict, ErrConflict, ErrConflict}}
	if _, err := Update(context.Background(), s.load, s.decide, s.save); !errors.Is(err, ErrConflict) ||
		len(s.ran) != 3*Tries {
		t.Fatalf("got %v, ran %v", err, s.ran)
	}
}

// Any other error ends Update at once: a failed decide saves nothing.
func TestUpdateStopsOnAnyOtherError(t *testing.T) {
	boom := errors.New("boom")
	s := &steps{saves: []error{boom}}
	if _, err := Update(context.Background(), s.load, s.decide, s.save); !errors.Is(err, boom) || len(s.ran) != 3 {
		t.Fatalf("got %v, ran %v", err, s.ran)
	}
	s = &steps{}
	decide := func(int) (int, error) { return 0, boom }
	if _, err := Update(context.Background(), s.load, decide, s.save); !errors.Is(err, boom) || len(s.ran) != 1 {
		t.Fatalf("got %v, ran %v", err, s.ran)
	}
}
