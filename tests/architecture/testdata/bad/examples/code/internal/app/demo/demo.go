// Package demo is a domain of the reference module, laid out as internal/app/.
package demo

// Demo is the entity of the domain, an aggregate: its package declares RehydrateDemo (GOARCH-51).
type Demo struct{ Name string }

// NewDemo creates a demo.
func NewDemo(name string) (Demo, error) { return Demo{Name: name}, nil }

// RehydrateDemo rebuilds a stored demo.
func RehydrateDemo(name string) (Demo, error) { return Demo{Name: name}, nil }

// Code is an opaque value object: its only field is unexported, and String is its text (GOARCH-25, GOARCH-27).
type Code struct{ v string }

// Pair is no value object: it hides two fields.
type Pair struct{ a, b string }

// String is the text of the code.
func (c Code) String() string { return c.v }

// Text is a getter of the code, named otherwise than String.
func (c Code) Text() string { return c.v }
