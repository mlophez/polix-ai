// Package store: the generic contract of a repository, as internal/platform/store declares it.
package store

import "context"

// Getter reads one aggregate.
type Getter[ID comparable, T any] interface {
	Get(ctx context.Context, id ID) (T, error)
}

// Repository loads and stores whole aggregates.
type Repository[ID comparable, T any] interface {
	Getter[ID, T]
	Save(ctx context.Context, v T) error
	Delete(ctx context.Context, id ID) error
}
