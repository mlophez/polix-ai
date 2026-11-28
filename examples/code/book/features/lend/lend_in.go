// Package lend is the use case LendBook of the reference module, a command in the sense of CQRS: it lends a
// book. The entry has injected what touches the outside (its Store, with the repositories it uses, the Kit of
// platform/kit and its Port), loads the values, calls the pure logic and stores and tells its result; the output
// gives the functions of the Port. It is not wired in cmd/polix (lend.md).
package lend

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/mlophez/polix-ai/examples/code/author"
	"github.com/mlophez/polix-ai/examples/code/book"
	"github.com/mlophez/polix-ai/internal/platform/cli"
	"github.com/mlophez/polix-ai/internal/platform/kit"
	"github.com/mlophez/polix-ai/internal/platform/store"
)

// Store is the storage LendBook uses: the repositories it needs, and nothing else. It saves only the book, the
// aggregate of its domain, so it has the Repository of book; it only reads the author, so it has a Getter of author,
// and the compiler keeps it from writing one. cmd/polix fills it with the adapters of one technology.
// RULE: each use case declares its own Store, in its in file: only fields of type store.Repository or store.Getter
// RULE: (GOARCH-53), never a client, a Port nor the Kit, and only the ones it uses.
// RULE: a command has the Repository of its own domain at most, and a Getter of every other one it reads.
type Store struct {
	Books   book.Repository                        // loads and saves the book lent
	Authors store.Getter[author.ID, author.Author] // reads the author of the book
}

// Port is what LendBook needs from outside its slice that no repository gives, as injectable functions: one
// field per capability, never an interface nor an object that grows. It is declared here, where the entry uses it,
// and no other slice uses it; the output gives each function (NotifyLoan for the field NotifyLoan). Every field is required (GOARCH-54).
// RULE: the Port is a struct of injectable functions, one field per capability: never a large interface nor an object.
// RULE: the Port is declared in the use case that uses it, no other use case uses it, and it holds only what no
// RULE: repository gives.
type Port struct {
	NotifyLoan func(ctx context.Context, b book.Book) error // tells that a book was lent
}

// In is the entry of LendBook, the imperative shell around the pure logic Lend. It has injected the three
// kinds of dependency a use case may have, and nothing else.
// RULE: the entry has injected at most three things, its Store, the Kit and its Port, and nothing else (GOARCH-53).
// RULE: The logic has none.
type In struct {
	Store Store   // its own: the repositories it uses
	Kit   kit.Kit // shared by every use case: the clock of the loan and the logger
	Port  Port    // its own: tells that the book was lent
}

// Command is the entry of LendBook on the CLI: `lend <id>`. It receives the entry in already built, with its
// dependencies injected, runs it and prints the result. It holds no business rule.
// RULE: Command receives the In already built and only translates the channel: arguments in, messages out.
func Command(in In) *cobra.Command {
	return &cobra.Command{
		Use:     "lend <id>",
		Short:   "Lend a book",
		Example: "  lend dune",
		Args:    cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			msg, err := in.Run(c.Context(), args[0])
			if err != nil {
				return err
			}
			cli.NewUI(c.OutOrStdout()).OK("%s", msg)
			return nil
		},
	}
}

// Run lends the book raw and returns the message to show, or the error of the channel.
// RULE: the entry parses the input into value objects and translates each domain error to its channel.
func (in In) Run(ctx context.Context, raw string) (string, error) {
	id, err := book.NewID(raw)
	if err != nil {
		return "", err
	}
	err = in.lend(ctx, id)
	switch {
	case errors.Is(err, book.ErrAlreadyLent):
		return fmt.Sprintf("%s was already lent", id), nil
	case errors.Is(err, book.ErrNotFound):
		return "", fmt.Errorf("no book %s", id)
	case errors.Is(err, author.ErrNotFound):
		return "", fmt.Errorf("book %s has an author that does not exist", id)
	case err != nil:
		return "", err
	}
	return fmt.Sprintf("%s lent", id), nil
}

// lend loads the book id and its author, asks the Kit the date, lets the logic decide, then stores the lent
// copy, tells it through the Port and logs it. It stores and tells nothing when a step before fails. When the Port
// fails after the Save, the book stays lent and the error says it was not told: a retry finds it already lent
// and does not tell it again.
// RULE: the entry is the imperative shell: it loads (Get), asks the Kit, calls the pure logic, then stores (Save) and
// RULE: tells (Port). It stores and tells nothing when a step before fails.
// RULE: an effect that fails after the Save says what was stored and what was not: the entry never hides it.
// RULE: a command saves only the aggregate of its domain: other modules are only read with Get.
func (in In) lend(ctx context.Context, id book.ID) error {
	b, err := in.Store.Books.Get(ctx, id)
	if err != nil {
		return err
	}
	by, err := in.Store.Authors.Get(ctx, b.Author)
	if err != nil {
		return err
	}
	lent, err := Lend(b, by, in.Kit.Now())
	if err != nil {
		return err
	}
	if err := in.Store.Books.Save(ctx, lent); err != nil {
		return err
	}
	if err := in.Port.NotifyLoan(ctx, lent); err != nil {
		return fmt.Errorf("book %s is lent but was not notified: %w", id, err)
	}
	in.Kit.Log.DebugContext(ctx, "book lent", "id", lent.ID, "at", lent.LentAt)
	return nil
}
