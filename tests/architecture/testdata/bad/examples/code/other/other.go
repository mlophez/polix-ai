// Package other: a second domain of the reference module, whose data the use cases of demo read (GOARCH-55).
package other

// ID is the identity of an Other.
type ID string

// Other is the aggregate.
type Other struct {
	ID ID
}
