package lend

import (
	"time"

	"github.com/mlophez/polix-ai/examples/code/author"
	"github.com/mlophez/polix-ai/examples/code/book"
)

// Lend is the logic of LendBook, a pure function: it decides on the values the entry loaded, the book b,
// its author by and the date at, and returns the lent copy to store or a domain error. It knows neither the
// channel, the repositories, the clock nor the Port: no context, no I/O.
//
// by must be the author of b: book.ErrOtherAuthor otherwise, a rule across the two aggregates that the entry,
// which loads by from b.Author, keeps; its own error, since the author exists. The rest of the rules are the
// invariants of the aggregate, which Book.Lend checks: ErrAlreadyLent when b is already lent.
// RULE: the logic is a pure function on domain values: no context, no Store, no Kit, no Port, no I/O.
// RULE: the logic decides what crosses aggregates; what holds inside one aggregate is its operation (b.Lend).
func Lend(b book.Book, by author.Author, at time.Time) (book.Book, error) {
	if by.ID != b.Author {
		return book.Book{}, book.ErrOtherAuthor
	}
	return b.Lend(at)
}
