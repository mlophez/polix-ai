// Package store declares the contract of every repository, generic over the identity and the aggregate it stores, so
// it imports no domain. A domain names its own with an alias (type Repository = store.Repository[ID, Book]), and each
// use case declares the Store it needs: a struct whose fields are only a Repository or a Getter (GOARCH-53).
package store

import "context"

// Getter reads one whole aggregate T by its identity ID. A use case that only reads an aggregate, as a command does
// with another domain, or a query with the one it shows, has a Getter: the compiler keeps it from writing.
// RULE: a use case receives a Getter of what it only reads, and a Repository only of what it saves.
type Getter[ID comparable, T any] interface {
	// Get returns the aggregate id, or the ErrNotFound of its domain.
	Get(ctx context.Context, id ID) (T, error)
}

// Repository loads and stores whole aggregates T by their identity ID: only Get, Save and Delete. Searches and lists
// are queries, which read through their Port, so a repository never grows a Find.
// RULE: a repository has only Get, Save and Delete: a domain aliases this type, and never declares its own interface.
type Repository[ID comparable, T any] interface {
	Getter[ID, T]
	// Save stores the whole aggregate, adding it or replacing the one with its identity.
	Save(ctx context.Context, v T) error
	// Delete removes the aggregate id, or returns the ErrNotFound of its domain.
	Delete(ctx context.Context, id ID) error
}
