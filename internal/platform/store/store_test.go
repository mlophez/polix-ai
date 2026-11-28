package store

import (
	"context"
	"errors"
	"testing"
)

// memory is a Repository of strings by int in memory, to show what implements the contract.
type memory map[int]string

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
