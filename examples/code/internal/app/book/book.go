// Package book is the catalog of the reference module of polix: the books of a fictional library, a model that shows
// the AI the target architecture of the document "Software Architecture for IA" (docs/architecture.md, "The reference
// module"). It is never part of the product (GOARCH-50). The domain holds the bricks of the business, all pure: the
// aggregate Book, its value objects, its policies (policy.go) and its specifications (filter.go). Whether a book is
// lent is not the catalog's: it is the circulation of the book, the aggregate loan.Loan, which changes often and on
// its own, while the catalog seldom changes.
package book

import (
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
)

// Book is the aggregate root: one book of the catalog, with its identity, its author and its tags.
// It is always valid: it is built only by NewBook or RehydrateBook, which check its invariants, and it changes only
// through its operations, which return a valid copy or a domain error. Its fields are public to be read, never
// assigned outside this package.
// RULE: an aggregate is always valid: it is built only by New<Aggregate> and Rehydrate<Aggregate>, which run validate.
// RULE: its fields are public to be read and never assigned outside its package: it changes only through its
// RULE: operations.
type Book struct {
	ID ID // its identity, which never changes
	// RULE: another aggregate is referenced by its ID, never embedded.
	Author author.ID // who wrote it: a reference to the aggregate of another domain, never the aggregate
	Tags   []Tag     // the words it is filed under, none twice
	// RULE: an aggregate carries its version, which Rehydrate sets and the repository checks on Save.
	Version int // how many times it was saved: 0 until the first Save
}

// ID is the identity of a book: one word, not empty. It is opaque: its value is unexported, so only NewID builds one,
// and a conversion such as book.ID("x y") does not compile.
// RULE: a value object is a struct with an unexported value, built only by its New<Type>: the compiler keeps any
// RULE: other code from building an invalid one.
type ID struct {
	v string
}

// Tag is a word a book is filed under: one word, not empty. It is opaque, as ID, and built only by NewTag.
type Tag struct {
	v string
}

// The domain errors, one per business rule that can fail. The inbound adapter translates them to its channel.
// RULE: one domain error per business rule that can fail; the inbound adapter translates them to its channel, the
// RULE: domain never writes a message for a channel.
var (
	ErrOtherAuthor    = errors.New("the author given is not the author of the book")
	ErrNotFound       = errors.New("the book does not exist")
	ErrInvalidID      = errors.New("a book id is one word, not empty")
	ErrInvalidTag     = errors.New("a tag is one word, not empty")
	ErrRepeatedTag    = errors.New("a book has a tag twice")
	ErrInvalidVersion = errors.New("the version of a book is not negative")
)

// NewID parses s into an ID, or ErrInvalidID.
func NewID(s string) (ID, error) {
	if !oneWord(s) {
		return ID{}, ErrInvalidID
	}
	return ID{v: s}, nil
}

// NewTag parses s into a Tag, or ErrInvalidTag.
func NewTag(s string) (Tag, error) {
	if !oneWord(s) {
		return Tag{}, ErrInvalidTag
	}
	return Tag{v: s}, nil
}

// String is the id as the storage and the channels write it.
func (i ID) String() string {
	return i.v
}

// String is the tag as the storage and the channels write it.
func (t Tag) String() string {
	return t.v
}

// NewBook creates a book, never saved, with its id, its author and its tags. Only the logic of a use
// case calls it.
// RULE: New<Aggregate> creates: the rules of creation and the invariants. Only the logic of a use case calls it.
func NewBook(id ID, by author.ID, tags []Tag) (Book, error) {
	return validate(Book{ID: id, Author: by, Tags: slices.Clone(tags)})
}

// RehydrateBook rebuilds a book that was stored, at its version. Only the adapters call it; it checks
// the invariants, never the rules of creation.
// RULE: Rehydrate<Aggregate> rebuilds what was stored: the invariants, never the rules of creation. Only the adapters
// RULE: call it.
func RehydrateBook(id ID, by author.ID, tags []Tag, version int) (Book, error) {
	return validate(Book{ID: id, Author: by, Tags: slices.Clone(tags), Version: version})
}

// validate checks the invariants, which hold always: an id, an author and tags that their New<Type> built, no tag
// twice, and a version that is not negative.
// RULE: validate checks every invariant, and every constructor and operation ends calling it.
func validate(b Book) (Book, error) {
	if b.ID == (ID{}) {
		return Book{}, ErrInvalidID
	}
	if b.Author == (author.ID{}) {
		return Book{}, author.ErrInvalidID
	}
	seen := map[Tag]bool{}
	for _, t := range b.Tags {
		if t == (Tag{}) {
			return Book{}, ErrInvalidTag
		}
		if seen[t] {
			return Book{}, ErrRepeatedTag
		}
		seen[t] = true
	}
	if b.Version < 0 {
		return Book{}, ErrInvalidVersion
	}
	return b, nil
}

// oneWord reports whether s is one word: not empty, without spaces nor control characters.
func oneWord(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}
