// Package close is the use case CloseLoan of the reference module, a command in the sense of CQRS: it returns a lent
// book to the library, closing its loan. It changes one aggregate, the loan, and reads nothing else: whether the book
// is lent is the loan's alone.
package close

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
	"github.com/mlophez/polix-ai/internal/platform/cli"
)

// Store is the storage CloseLoan uses: the Repository of loan, the aggregate it changes, and nothing else.
type Store struct {
	Loans loan.Repository // loads and saves the loan of the book
}

// In is the inbound port of CloseLoan: its Store and the Kit, and no Port, since nothing follows a return yet.
// Every field is required (GOARCH-54).
type In struct {
	Store Store   // its own: the repository it uses
	Kit   kit.Kit // shared by every use case: the clock of the return and the logger
}

// Command is the inbound adapter of CloseLoan for the CLI: `return <id>`, in the words of the library. A book that
// is not lent is told so, and the command succeeds: returning it again changes nothing.
func Command(in In) *cobra.Command {
	return &cobra.Command{
		Use:     "return <id>",
		Short:   "Return a lent book",
		Example: "  return dune",
		Args:    cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			id, err := book.NewID(args[0])
			if err != nil {
				return err
			}
			ui := cli.NewUI(c.OutOrStdout())
			_, err = in.Run(c.Context(), id)
			switch {
			case errors.Is(err, loan.ErrNotOpen):
				ui.OK("%s was not lent", id)
				return nil
			case errors.Is(err, store.ErrConflict):
				return fmt.Errorf("book %s changed while it was being returned, %d times: try again", id, store.Tries)
			case err != nil:
				return err
			}
			ui.OK("%s returned", id)
			return nil
		},
	}
}

// Run returns the book id and gives its closed loan, or a domain error: it knows no channel. It runs on the skeleton
// store.Update: load the loan, the logic Close, and save it.
func (in In) Run(ctx context.Context, id book.ID) (loan.Loan, error) {
	closed, err := store.Update(ctx, func(ctx context.Context) (loan.Loan, error) { return in.Store.Loans.Get(ctx, id) },
		func(l loan.Loan) (loan.Loan, error) { return Close(l, in.Kit.Now()) },
		in.Store.Loans.Save)
	if err != nil {
		return loan.Loan{}, err
	}
	in.Kit.Log.DebugContext(ctx, "loan closed", "book", closed.Book, "at", closed.ClosedAt)
	return closed, nil
}
