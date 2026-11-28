// Package list is the use case ListBook of the reference module, a query in the sense of CQRS: it lists the books of
// the library with the name of their author. The entry has injected the Kit of platform/kit and its Port, and no
// Store, since it uses no repository; it parses the flags into Criteria, loads the books through the Port and prints
// them; the output gives the functions of the Port, which filter in the storage and join the authors. It is not wired in cmd/polix
// (list.md).
package list

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/mlophez/polix-ai/examples/code/book"
	"github.com/mlophez/polix-ai/internal/platform/cli"
	"github.com/mlophez/polix-ai/internal/platform/kit"
)

// Criteria is what ListBook asks the storage for. The PortAdapter turns it into the filter of its technology, as a
// WHERE in SQL, and orders the views by id; the zero value asks for every available book.
// RULE: a query passes its filters to its Port as Criteria of domain values: the storage filters, never the entry.
type Criteria struct {
	Tag book.Tag // only the books with this tag; empty for any
	All bool     // the lent books too; without it only the available ones
}

// Port is what ListBook needs from outside its slice, as injectable functions: one field per capability. It is
// declared here, where the entry uses it, and no other slice uses it; the output gives each function (LoadBooks for
// the field LoadBooks). Every field is required (GOARCH-54).
// RULE: a query has a Port too, of injectable functions: it loads its ReadModel through it.
// RULE: a field of the Port is named for what the use case asks, in the words of the business (LoadBooks,
// RULE: NotifyLoan): never for its technical shape (Views, Rows, Query, Fetch).
// RULE: the Port of a query takes Criteria, never a technology (a folder, a table): the PortAdapter is built with it.
type Port struct {
	LoadBooks func(ctx context.Context, c Criteria) ([]View, error) // the books that meet c, ordered by id
}

// In is the entry of ListBook, the imperative shell around its Port. It has injected the Kit and its Port, and no
// Store: a query lists through its Port, never through a repository, so ListBook needs none.
// RULE: a query has injected the same kinds of thing as a command, and only those it uses: its Store, the Kit, its Port.
// RULE: a query lists through its Port, so a repository never grows a Find. When it shows one aggregate (a detail),
// RULE: its Store has only store.Getter fields, so the compiler keeps it from writing; never one Get per row.
type In struct {
	Kit  kit.Kit // shared by every use case: the logger
	Port Port    // its own: loads the books
}

// Command is the entry of ListBook on the CLI: `list [--tag <tag>] [--all]`. It receives the entry in already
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
				ui.Line("%s", v.Line())
			}
			ui.OK("%d books", len(views))
			return nil
		},
	}
	c.Flags().StringVar(&tag, "tag", "", "only the books with this tag")
	c.Flags().BoolVar(&all, "all", false, "the lent books too")
	return c
}

// Run parses the flags into Criteria, loads the books that meet them through the Port and logs how many there are.
// A tag that is not one word is book.ErrInvalidTag, and the Port is not asked.
// RULE: the entry parses the input into value objects, then loads through the Port what the storage filtered.
func (in In) Run(ctx context.Context, tag string, all bool) ([]View, error) {
	c := Criteria{All: all}
	if tag != "" {
		t, err := book.NewTag(tag)
		if err != nil {
			return nil, err
		}
		c.Tag = t
	}
	views, err := in.Port.LoadBooks(ctx, c)
	if err != nil {
		return nil, err
	}
	in.Kit.Log.DebugContext(ctx, "books listed", "tag", c.Tag, "all", c.All, "count", len(views))
	return views, nil
}
