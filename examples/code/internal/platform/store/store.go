// Package store declares the contract of every repository, generic over the identity and the aggregate it stores, so
// it imports no domain, and Update, the skeleton every command runs on it. A domain names its own repository with an
// alias (type Repository = store.Repository[ID, Book]), and each use case declares the Store it needs: a struct whose
// fields are only a Repository or a Getter (GOARCH-53).
package store

import (
	"context"
	"errors"
)

// Getter reads one whole aggregate T by its identity ID. A use case that only reads an aggregate, as a command does
// with another domain, or a query with the one it shows, has a Getter: the compiler keeps it from writing.
type Getter[ID comparable, T any] interface {
	// Get returns the aggregate id, or the ErrNotFound of its domain.
	Get(ctx context.Context, id ID) (T, error)
}

// Repository loads and stores whole aggregates T by their identity ID: only Get, Save and Delete. Searches and lists
// are queries, which read through their Port, so a repository never grows a Find.
type Repository[ID comparable, T any] interface {
	Getter[ID, T]
	// Save stores the whole aggregate, at once: it adds an aggregate of version 0, and
	// replaces one of version n only while the stored one is still n. Otherwise it stores nothing and returns
	// ErrConflict: someone saved it since it was loaded.
	Save(ctx context.Context, v T) error
	// Delete removes the aggregate id, or returns the ErrNotFound of its domain.
	Delete(ctx context.Context, id ID) error
}

// ErrConflict is the error of a Save whose aggregate changed in the storage since it was loaded: two runs loaded the
// same version and the other one saved first.
var ErrConflict = errors.New("it changed since it was loaded")

// Tries is how many times Update runs a command whose Save meets a conflict, the first one included.
const Tries = 3

// Update is the skeleton of every command: it loads what the command needs, lets the pure logic decide the new state
// of the aggregate, and saves it, in this order and never another. When the Save meets ErrConflict, it runs the three
// steps again on what is stored now, up to Tries times, and then returns ErrConflict. Any other error ends it at once,
// with nothing saved after it. It returns what it saved.
func Update[S, T any](ctx context.Context, load func(context.Context) (S, error), decide func(S) (T, error),
	save func(context.Context, T) error) (T, error) {
	var zero T
	for range Tries {
		loaded, err := load(ctx)
		if err != nil {
			return zero, err
		}
		next, err := decide(loaded)
		if err != nil {
			return zero, err
		}
		err = save(ctx, next)
		if errors.Is(err, ErrConflict) {
			continue
		}
		if err != nil {
			return zero, err
		}
		return next, nil
	}
	return zero, ErrConflict
}
