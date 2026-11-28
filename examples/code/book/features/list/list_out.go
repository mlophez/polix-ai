package list

import (
	"context"
	"slices"
	"strings"

	authoryaml "github.com/mlophez/polix-ai/examples/code/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/book"
	bookyaml "github.com/mlophez/polix-ai/examples/code/book/adapters/yaml"
)

// LoadBooksYAML is the PortAdapter of Port.LoadBooks on yaml files: it returns the function that loads the books of
// the library of the folder dir straight into the ReadModel, from the Table the adapters of book and author export,
// without the aggregates nor the repositories. It keeps the books that meet the Criteria, joins the name of each
// author, empty when the author is not in the library, and orders them by id, as LoadBooksSQLite does in one query.
// RULE: the PortAdapter of a query turns the Criteria into the filter and the order of its storage (WHERE, ORDER BY):
// RULE: the entry never reads everything to filter it.
// RULE: it reads the storage of every module its ReadModel needs through the Table and Row their adapters export,
// RULE: never a copy of their format nor their Repository, and joins it here, never one Get per row; the modules it
// RULE: reads are in its .md, under Data of other domains.
func LoadBooksYAML(dir string) func(context.Context, Criteria) ([]View, error) {
	return func(ctx context.Context, c Criteria) ([]View, error) {
		books, err := bookyaml.Table{Dir: dir}.Rows(ctx)
		if err != nil {
			return nil, err
		}
		authors, err := authoryaml.Table{Dir: dir}.Rows(ctx)
		if err != nil {
			return nil, err
		}
		names := make(map[string]string, len(authors))
		for _, a := range authors {
			names[a.ID] = a.Name
		}
		var views []View
		for _, b := range books {
			lent := b.Status == string(book.Lent)
			if (c.Tag != "" && !slices.Contains(b.Tags, string(c.Tag))) || (lent && !c.All) {
				continue
			}
			views = append(views, View{ID: b.ID, Author: names[b.Author], Tags: b.Tags, Lent: lent})
		}
		slices.SortFunc(views, func(x, y View) int { return strings.Compare(x.ID, y.ID) })
		return views, nil
	}
}
