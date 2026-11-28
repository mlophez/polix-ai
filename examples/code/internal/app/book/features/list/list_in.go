// Package list is the use case ListBook of the reference module, a query in the sense of CQRS: it lists the books of
// the library with the name of their author. Its inbound port has injected the Kit of platform/kit and its Port, and no
// Store, since it uses no repository; it parses the flags into a Filter, made of the specifications of the domains
// book and loan, loads the books through the Port and prints them. It has no logic: it decides nothing, the
// specifications of the domains do.
// The out files give the functions of the Port, one per technology, which filter in the storage and join the authors.
package list

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
	"github.com/mlophez/polix-ai/internal/platform/cli"
)

// Port is what ListBook needs from outside its slice, as injectable functions: one field per capability. It is
// declared here, where In uses it, and no other slice uses it; the out files give each function (LoadBooks for
// the field LoadBooks). Every field is required (GOARCH-54).
// RULE: a query has a Port too, of injectable functions: it loads its read model through it.
// RULE: a field of the Port is named for what the use case asks, in the words of the business (LoadBooks, NotifyLoan):
// RULE: never for its technical shape (Views, Rows, Query, Fetch).
// RULE: the Port of a query takes the Filter of the domain, never a technology (a folder, a table): the outbound
// RULE: adapter is built with it.
type Port struct {
	LoadBooks func(ctx context.Context, f Filter) ([]View, error) // the books that meet f, ordered by id
}

// Filter is what ListBook asks the storage for: the specification of each domain it filters, the catalog (a tag) and
// the circulation (the lent books too). It holds no rule: a view meets it when it meets both, each by the Match of
// its domain. Its zero value asks for every book in the library.
// RULE: a query that filters what several domains hold composes the specification of each, never one of its own.
type Filter struct {
	Book book.Filter // the books with a tag
	Loan loan.Filter // the lent books too
}

// View is the read model of ListBook: a flat row with only what the list shows, joined from two aggregates, the book
// and its author, in values of the domain. It is neither aggregate: the outbound adapter fills it from its own rows.
// RULE: a query reads into its own read model, a flat struct with only what it shows: never an aggregate. It may join
// RULE: several aggregates: their boundaries bind the writes, not the reads.
type View struct {
	ID     book.ID     // the id of the book
	Author string      // the name of its author; empty when the author is not in the library
	Tags   []book.Tag  // the tags of the book
	Status loan.Status // open while the book is lent, closed otherwise
}

// In is the inbound port of ListBook. It has injected the Kit and its Port, and no
// Store: a query lists through its Port, never through a repository, so ListBook needs none.
// RULE: a query has injected the same kinds of thing as a command, and only those it uses: its Store, the Kit, its
// RULE: Port.
// RULE: a query lists through its Port, so a repository never grows a Find. When it shows one aggregate (a detail), its
// RULE: Store has only store.Getter fields, so the compiler keeps it from writing; never one Get per row.
type In struct {
	Kit  kit.Kit // shared by every use case: the logger
	Port Port    // its own: loads the books
}

// Command is the inbound adapter of ListBook for the CLI: `list [--tag <tag>] [--all]`. It receives In already
// built, with its dependencies injected, runs it and prints one line per view. It holds no business rule.
// RULE: Command receives the In already built and only translates the channel: flags in, lines out.
func Command(in In) *cobra.Command {
	var tag string
	var all bool
	c := &cobra.Command{
		Use:     "list",
		Short:   "List the books of the library",
		Example: "  list\n  list --tag novel --all",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			views, err := in.Run(c.Context(), tag, all)
			if err != nil {
				return err
			}
			ui := cli.NewUI(c.OutOrStdout())
			for _, v := range views {
				ui.Line("%s", line(v))
			}
			ui.OK("%d books", len(views))
			return nil
		},
	}
	c.Flags().StringVar(&tag, "tag", "", "only the books with this tag")
	c.Flags().BoolVar(&all, "all", false, "the lent books too")
	return c
}

// Run parses the flags into a Filter, loads the books that meet it through the Port and logs how many there
// are. A tag that is not one word is book.ErrInvalidTag, and the Port is not asked.
// RULE: Run parses the input into value objects, then loads through the Port what the storage filtered.
func (in In) Run(ctx context.Context, tag string, all bool) ([]View, error) {
	var t book.Tag
	if tag != "" {
		var err error
		if t, err = book.NewTag(tag); err != nil {
			return nil, err
		}
	}
	f := Filter{Book: book.Filter{Tag: t}, Loan: loan.Filter{All: all}}
	views, err := in.Port.LoadBooks(ctx, f)
	if err != nil {
		return nil, err
	}
	in.Kit.Log.DebugContext(ctx, "books listed", "tag", f.Book.Tag, "all", f.Loan.All, "count", len(views))
	return views, nil
}
