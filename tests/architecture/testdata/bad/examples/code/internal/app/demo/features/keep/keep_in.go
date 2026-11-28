// Package keep: the entry of a use case of the reference module whose Store and In hold what they may not (GOARCH-53).
package keep

import (
	"io"

	"example.com/app/examples/code/internal/app/demo"
	"example.com/app/examples/code/internal/platform/kit"
	"example.com/app/examples/code/internal/platform/store"
)

// Store holds the Repository of its own noun, a Getter of any, the Repository of another aggregate and a writer.
type Store struct {
	Demos  store.Repository[string, demo.Demo]
	Others store.Getter[string, int]
	Counts store.Repository[string, int]
	Out    io.Writer
	io.Closer
}

// Port is the port of the use case.
type Port struct{}

// In holds its Store, the Kit and its Port, and a writer besides.
type In struct {
	Store Store
	Kit   kit.Kit
	Port  Port
	Out   io.Writer
	io.Reader
}
