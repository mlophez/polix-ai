// Package demo is a domain of the reference module, laid out as internal/app/.
package demo

// Demo is the entity of the domain, an aggregate: its package declares RehydrateDemo (GOARCH-51).
type Demo struct{ Name string }

// NewDemo creates a demo.
func NewDemo(name string) (Demo, error) { return Demo{Name: name}, nil }

// RehydrateDemo rebuilds a stored demo.
func RehydrateDemo(name string) (Demo, error) { return Demo{Name: name}, nil }
