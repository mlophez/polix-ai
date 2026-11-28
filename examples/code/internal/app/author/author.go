// Package author is the second domain of the reference module of polix (docs/architecture.md, "The reference
// module"): the authors of the books. It exists to show a use case of one module that reads another one: OpenLoan
// reads the author of a book through a store.Getter, and the policy book.WrittenBy decides on both. An Author is an
// aggregate, always valid: it is built only by NewAuthor or RehydrateAuthor, which check its invariants.
package author

import (
	"errors"
	"strings"
	"unicode"
)

// Author is the aggregate root. Its fields are public to be read, never assigned outside this package.
// RULE: every module has the same shape: its aggregate, its Repository and its adapters/<technology>/.
type Author struct {
	ID      ID     // its identity, which never changes
	Name    string // how it is called; not empty
	Version int    // how many times it was saved: 0 until the first Save, which the repository checks
}

// ID is the identity of an author: one word, not empty. It is opaque: its value is unexported, so only NewID builds
// one, and a conversion such as author.ID("x y") does not compile.
// RULE: a value object is a struct with an unexported value, built only by its New<Type>: the compiler keeps any
// RULE: other code from building an invalid one.
type ID struct {
	v string
}

// The domain errors, one per business rule that can fail. The inbound adapter translates them to its channel.
var (
	ErrNotFound       = errors.New("the author does not exist")
	ErrInvalidID      = errors.New("an author id is one word, not empty")
	ErrInvalidName    = errors.New("an author has a name")
	ErrInvalidVersion = errors.New("the version of an author is not negative")
)

// NewID parses s into an ID, or ErrInvalidID.
func NewID(s string) (ID, error) {
	if !oneWord(s) {
		return ID{}, ErrInvalidID
	}
	return ID{v: s}, nil
}

// String is the id as the storage and the channels write it.
func (i ID) String() string {
	return i.v
}

// NewAuthor creates an author with its id and name, never saved. Only the logic of a use case calls it.
func NewAuthor(id ID, name string) (Author, error) {
	return validate(Author{ID: id, Name: strings.TrimSpace(name)})
}

// RehydrateAuthor rebuilds an author that was stored, at its version. Only the adapters call it; it checks the
// invariants.
func RehydrateAuthor(id ID, name string, version int) (Author, error) {
	return validate(Author{ID: id, Name: name, Version: version})
}

// validate checks the invariants, which hold always: an id, a name and a version that is not negative.
func validate(a Author) (Author, error) {
	if a.ID == (ID{}) {
		return Author{}, ErrInvalidID
	}
	if strings.TrimSpace(a.Name) == "" {
		return Author{}, ErrInvalidName
	}
	if a.Version < 0 {
		return Author{}, ErrInvalidVersion
	}
	return a, nil
}

// oneWord reports whether s is one word: not empty, without spaces nor control characters.
func oneWord(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}
