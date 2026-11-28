package open

import (
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// Open is the logic of OpenLoan: a composition of functions of the domain and nothing else (GOARCH-56). The policy
// book.WrittenBy, that the author loaded is the author of the book, then the operation Loan.Open, which returns the
// open loan or loan.ErrAlreadyOpen. It writes no rule of its own: a new rule goes to the domain, and the logic only
// decides the order of the steps.
// RULE: the logic is a composition of functions of the domain in the monad of the error: no context, no Store, no
// RULE: Kit, no Port, no I/O, no condition of its own.
func Open(l loan.Loan, b book.Book, a author.Author, at time.Time) (loan.Loan, error) {
	if err := book.WrittenBy(b, a); err != nil {
		return loan.Loan{}, err
	}
	return l.Open(at)
}
