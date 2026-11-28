// Package wire: the entry of a use case of the reference module whose wiring leaves fields out (GOARCH-54).
package wire

import (
	"example.com/app/examples/code/internal/app/demo"
	"example.com/app/examples/code/internal/platform/kit"
	"example.com/app/examples/code/internal/platform/store"
)

// Store holds the repositories of the use case.
type Store struct {
	Demos  store.Repository[string, demo.Demo]
	Others store.Getter[string, int]
}

// Port holds two capabilities.
type Port struct {
	Notify func() error
	Load   func() error
}

// In holds its Store, the Kit and its Port.
type In struct {
	Store Store
	Kit   kit.Kit
	Port  Port
}
