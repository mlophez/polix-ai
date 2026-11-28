// Package open is the use case OpenLoan of the reference module, a command in the sense of CQRS: it lends a book,
// opening its loan. It only assembles bricks: the skeleton store.Update runs it, its load reads through its Store, its
// logic composes a policy of book and an operation of loan, and the Save of the repository stores the loan, the one
// aggregate it changes. What follows a loan is not its business: it calls Port.Opened with the open loan, and the
// composition root decides what that is (today NotifyLoan), so OpenLoan never imports another use case.
package open

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
	"github.com/mlophez/polix-ai/internal/platform/cli"
)

// Store is the storage OpenLoan uses: the repositories it needs, and nothing else. It changes only the loan, the
// aggregate of its domain, so it has the Repository of loan; it only reads the book and its author, so it has a
// Getter of each, and the compiler keeps it from writing them.
// RULE: each use case declares its own Store, in its in file: only fields of type store.Repository or store.Getter
// RULE: (GOARCH-53), never a client, a Port nor the Kit, and only the ones it uses.
// RULE: a command changes one aggregate, of its own domain: one Repository at most, and a Getter of every other one
// RULE: it reads.
type Store struct {
	Loans   loan.Repository                        // loads and saves the loan of the book
	Books   store.Getter[book.ID, book.Book]       // reads the book, which must exist
	Authors store.Getter[author.ID, author.Author] // reads the author of the book
}

// Port is what OpenLoan needs from outside its slice, as injectable functions. Every field is required (GOARCH-54).
// RULE: a command that others follow names what happened in its Port (Opened), never who follows it: the composition
// RULE: root wires there the Run of the use case that follows, so the use cases compose without importing each other.
type Port struct {
	Opened func(ctx context.Context, l loan.Loan) error // what follows a loan, once it is saved
}

// In is the inbound port of OpenLoan. It has injected the three kinds of dependency a use case may have: its Store,
// the Kit and its Port. Every field is required (GOARCH-54).
// RULE: In has injected at most three things, its Store, the Kit and its Port, and nothing else (GOARCH-53).
type In struct {
	Store Store   // its own: the repositories it uses
	Kit   kit.Kit // shared by every use case: the clock of the loan and the logger
	Port  Port    // its own: what follows a loan
}

// loaded is what the logic of OpenLoan decides on: the loan, the book and its author, as Store loaded them.
type loaded struct {
	loan   loan.Loan
	book   book.Book
	author author.Author
}

// Command is the inbound adapter of OpenLoan for the CLI: `lend <id>`, in the words of the library. It parses the
// argument into a book.ID, runs In.Run and translates its result and each domain error into what the CLI prints and
// its exit. It holds no business rule.
// RULE: Command receives the In already built and only translates the channel: arguments in, messages and errors
// RULE: out. Run knows no channel, so another channel (HTTP, an agent) wraps the same Run.
func Command(in In) *cobra.Command {
	return &cobra.Command{
		Use:     "lend <id>",
		Short:   "Lend a book",
		Example: "  lend dune",
		Args:    cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			id, err := book.NewID(args[0])
			if err != nil {
				return err
			}
			ui := cli.NewUI(c.OutOrStdout())
			_, err = in.Run(c.Context(), id)
			switch {
			case errors.Is(err, loan.ErrAlreadyOpen):
				ui.OK("%s was already lent", id)
				return nil
			case errors.Is(err, book.ErrNotFound):
				return fmt.Errorf("no book %s", id)
			case errors.Is(err, author.ErrNotFound):
				return fmt.Errorf("book %s has an author that does not exist", id)
			case errors.Is(err, store.ErrConflict):
				return fmt.Errorf("book %s changed while it was being lent, %d times: try again", id, store.Tries)
			case err != nil:
				return err
			}
			ui.OK("%s lent", id)
			return nil
		},
	}
}

// Run lends the book id and returns its open loan, or a domain error: it knows no channel. The skeleton store.Update
// runs its three steps, load, the logic Open and the Save of the loan, and runs them again when someone saved the
// loan meanwhile. Once saved, it calls Port.Opened. The loan stands whatever follows it: an error of Port.Opened is
// logged as a warning, never returned, and nothing tries it again.
// RULE: the Run of a command runs on store.Update: it gives only its load, its decide (the logic) and its save.
// RULE: what follows a command runs after its save and never undoes it: its error is a warning of the Kit.
func (in In) Run(ctx context.Context, id book.ID) (loan.Loan, error) {
	opened, err := store.Update(ctx,
		func(ctx context.Context) (loaded, error) { return in.load(ctx, id) },
		func(l loaded) (loan.Loan, error) { return Open(l.loan, l.book, l.author, in.Kit.Now()) },
		in.Store.Loans.Save)
	if err != nil {
		return loan.Loan{}, err
	}
	in.Kit.Log.DebugContext(ctx, "loan opened", "book", opened.Book, "at", opened.OpenedAt)
	if err := in.Port.Opened(ctx, opened); err != nil {
		in.Kit.Log.WarnContext(ctx, "the book was lent, but what follows the loan failed", "book", opened.Book,
			"error", err)
	}
	return opened, nil
}

// load reads the book id, its author and its loan through the Store.
// RULE: a command reads other modules only through the Getter of its Store.
func (in In) load(ctx context.Context, id book.ID) (loaded, error) {
	b, err := in.Store.Books.Get(ctx, id)
	if err != nil {
		return loaded{}, err
	}
	a, err := in.Store.Authors.Get(ctx, b.Author)
	if err != nil {
		return loaded{}, err
	}
	l, err := in.Store.Loans.Get(ctx, id)
	if err != nil {
		return loaded{}, err
	}
	return loaded{loan: l, book: b, author: a}, nil
}
