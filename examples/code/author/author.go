// Package author is the second domain of the reference module of polix (docs/architecture.md, "The reference
// module"): the authors of the books. It exists to show a use case of one module that has the repository of
// another one injected: LendBook checks through author.Repository that the author of a book exists. An
// Author is an aggregate, always valid: it is built only by NewAuthor or RehydrateAuthor, which check its invariants.
package author

import (
	"errors"
	"strings"
)

// Author is the aggregate root. Its fields are public to be read, never assigned outside this package.
// RULE: every module has the same shape: its aggregate, its Repository and its adapters/<technology>/.
type Author struct {
	ID   ID     // its identity, which never changes
	Name string // how it is called; not empty
}

// ID is the identity of an author: one word, not empty. It is a value object, built only by NewID.
type ID string

// The domain errors, one per business rule that can fail. The entry translates them to its channel.
var (
	ErrNotFound    = errors.New("the author does not exist")
	ErrInvalidID   = errors.New("an author id is one word, not empty")
	ErrInvalidName = errors.New("an author has a name")
)

// NewID parses s into an ID, or ErrInvalidID.
func NewID(s string) (ID, error) {
	if !oneWord(s) {
		return "", ErrInvalidID
	}
	return ID(s), nil
}

// NewAuthor creates an author with its id and name. Only the logic of a use case calls it.
func NewAuthor(id ID, name string) (Author, error) {
	return validate(Author{ID: id, Name: strings.TrimSpace(name)})
}

// RehydrateAuthor rebuilds an author that was stored. Only the adapters call it; it checks the invariants.
func RehydrateAuthor(id ID, name string) (Author, error) {
	return validate(Author{ID: id, Name: name})
}

// validate checks the invariants, which hold always: an id of one word and a name.
func validate(a Author) (Author, error) {
	if !oneWord(string(a.ID)) {
		return Author{}, ErrInvalidID
	}
	if strings.TrimSpace(a.Name) == "" {
		return Author{}, ErrInvalidName
	}
	return a, nil
}

// oneWord reports whether s is one word: not empty and without spaces.
func oneWord(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t\n")
}
