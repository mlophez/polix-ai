// Package book is the domain of the reference module of polix: the books of a fictional library, a model that shows
// the AI the target architecture of the document "Software Architecture for IA" (docs/architecture.md, "The reference
// module"). It is never part of the product (GOARCH-50). A Book is an aggregate: one entry of books.yaml, with its
// identity, its author, its tags, its status and when it was lent. It is always valid: it is built only by NewBook or
// RehydrateBook, which check its invariants, and it changes only through its operations, which return a valid copy
// or a domain error.
package book

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/mlophez/polix-ai/examples/code/author"
)

// Book is the aggregate root. Its fields are public to be read, never assigned outside this package: it changes
// only through its operations.
// RULE: an aggregate is always valid: it is built only by New<Aggregate> and Rehydrate<Aggregate>, which run validate.
// RULE: its fields are public to be read and never assigned outside its package: it changes only through its operations.
type Book struct {
	ID ID // its identity, which never changes
	// RULE: another aggregate is referenced by its ID, never embedded.
	Author author.ID // who wrote it: a reference to the aggregate of another domain, never the aggregate
	Tags   []Tag     // the words it is filed under, none twice
	Status Status    // available or lent
	LentAt time.Time // when it was lent: zero while available, set when lent
}

// ID is the identity of a book: one word, not empty. It is a value object, built only by NewID.
// RULE: a value object is a type of its own, built only by its New<Type>, which validates it.
type ID string

// Tag is a word a book is filed under: one word, not empty. It is a value object, built only by NewTag.
type Tag string

// Status is where a book is in its life: Available, then Lent.
type Status string

// The domain errors, one per business rule that can fail. The entry translates them to its channel.
// RULE: one domain error per business rule that can fail; the entry translates them to its channel, the domain never
// RULE: writes a message for a channel.
// RULE: a rule that fails returns its own error, never the ErrNotFound of another domain for what is no absence.
var (
	ErrAlreadyLent   = errors.New("the book is already lent")
	ErrOtherAuthor   = errors.New("the author given is not the author of the book")
	ErrNotFound      = errors.New("the book does not exist")
	ErrInvalidID     = errors.New("a book id is one word, not empty")
	ErrInvalidTag    = errors.New("a tag is one word, not empty")
	ErrRepeatedTag   = errors.New("a book has a tag twice")
	ErrUnknownStatus = errors.New("the status of a book is available or lent")
	ErrInvalidLoan   = errors.New("a lent book has the date it was lent, and an available one has none")
)

// The statuses of a book.
const (
	Available Status = "available"
	Lent      Status = "lent"
)

// NewID parses s into an ID, or ErrInvalidID.
func NewID(s string) (ID, error) {
	if !oneWord(s) {
		return "", ErrInvalidID
	}
	return ID(s), nil
}

// NewTag parses s into a Tag, or ErrInvalidTag.
func NewTag(s string) (Tag, error) {
	if !oneWord(s) {
		return "", ErrInvalidTag
	}
	return Tag(s), nil
}

// NewBook creates a book, available, with its id, its author and its tags. Only the logic of a use case calls
// it.
// RULE: New<Aggregate> creates: the rules of creation and the invariants. Only the logic of a use case calls it.
func NewBook(id ID, by author.ID, tags []Tag) (Book, error) {
	return validate(Book{ID: id, Author: by, Tags: slices.Clone(tags), Status: Available})
}

// RehydrateBook rebuilds a book that was stored, in any status. Only the adapters call it; it checks the
// invariants, never the rules of creation.
// RULE: Rehydrate<Aggregate> rebuilds what was stored: the invariants, never the rules of creation. Only the adapters call it.
func RehydrateBook(id ID, by author.ID, tags []Tag, status Status, lentAt time.Time) (Book, error) {
	return validate(Book{ID: id, Author: by, Tags: slices.Clone(tags), Status: status, LentAt: lentAt})
}

// Lend marks the book as lent at the time at, on a copy: ErrAlreadyLent when it already is. The date comes as a
// parameter: the domain never reads the clock.
// RULE: an operation returns a valid copy or a domain error, and never changes its receiver.
// RULE: the domain does no I/O and never reads the clock: the time comes as a parameter.
func (b Book) Lend(at time.Time) (Book, error) {
	if b.Status == Lent {
		return b, ErrAlreadyLent
	}
	b.Tags = slices.Clone(b.Tags)
	b.Status = Lent
	b.LentAt = at
	return validate(b)
}

// validate checks the invariants, which hold always: an id and tags of one word, an author id that author.NewID
// accepts, no tag twice, a known status, and a date of loan only when lent.
// RULE: validate checks every invariant, and every constructor and operation ends calling it.
// RULE: a value of another domain is checked by that domain (author.NewID), never by a copy of its rule.
func validate(b Book) (Book, error) {
	if !oneWord(string(b.ID)) {
		return Book{}, ErrInvalidID
	}
	seen := map[Tag]bool{}
	for _, t := range b.Tags {
		if !oneWord(string(t)) {
			return Book{}, ErrInvalidTag
		}
		if seen[t] {
			return Book{}, ErrRepeatedTag
		}
		seen[t] = true
	}
	if _, err := author.NewID(string(b.Author)); err != nil {
		return Book{}, err
	}
	if b.Status != Available && b.Status != Lent {
		return Book{}, ErrUnknownStatus
	}
	if (b.Status == Lent) == b.LentAt.IsZero() {
		return Book{}, ErrInvalidLoan
	}
	return b, nil
}

// oneWord reports whether s is one word: not empty and without spaces.
func oneWord(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t\n")
}
