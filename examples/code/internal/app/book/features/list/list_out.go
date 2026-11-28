package list

import (
	"context"
	"slices"
	"strings"

	authoryaml "github.com/mlophez/polix-ai/examples/code/internal/app/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	bookyaml "github.com/mlophez/polix-ai/examples/code/internal/app/book/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	loanyaml "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/yaml"
)

// LoadBooksYAML is the outbound adapter of Port.LoadBooks on yaml files: it returns the function that loads the books
// of the library of the folder dir straight into the read model, from the Table the adapters of book and author export,
// without the aggregates nor the repositories. It keeps the books that meet the Criteria, joins the name of each
// author, empty when the author is not in the library, and orders them by id, as LoadBooksSQLite does in one query. A
// yaml file cannot filter, so it reads every row and filters with the Match of each specification of its Filter. A
// row that is not valid is the error of the domain.
// RULE: the outbound adapter of a query filters in the storage when the storage can (WHERE, ORDER BY), and with the
// RULE: Match of the Filter of the domain when it cannot: never with a filter of its own.
// RULE: it reads the storage of every module its read model needs through the Table and Row their adapters export,
// RULE: never a copy of their format nor their Repository, and joins it here, never one Get per row; the modules it
// RULE: reads are in its .md, under Data of other domains.
func LoadBooksYAML(dir string) func(context.Context, Filter) ([]View, error) {
	return func(ctx context.Context, f Filter) ([]View, error) {
		books, err := bookyaml.Table{Dir: dir}.Rows(ctx)
		if err != nil {
			return nil, err
		}
		authors, err := authoryaml.Table{Dir: dir}.Rows(ctx)
		if err != nil {
			return nil, err
		}
		loans, err := loanyaml.Table{Dir: dir}.Rows(ctx)
		if err != nil {
			return nil, err
		}
		statuses := make(map[string]string, len(loans))
		for _, l := range loans {
			statuses[l.Book] = l.Status
		}
		names := make(map[string]string, len(authors))
		for _, a := range authors {
			names[a.ID] = a.Name
		}
		var views []View
		for _, b := range books {
			v, err := toView(b.ID, names[b.Author], b.Tags, statuses[b.ID])
			if err != nil {
				return nil, err
			}
			if f.Book.Match(v.Tags) && f.Loan.Match(v.Status) {
				views = append(views, v)
			}
		}
		slices.SortFunc(views, func(x, y View) int { return strings.Compare(x.ID.String(), y.ID.String()) })
		return views, nil
	}
}

// toView parses a stored book into the read model, through the New and Parse of the domain: a value that is not valid
// is the error of the domain, and a book without a loan stored is closed. Both outbound adapters read with it.
func toView(id, author string, tags []string, status string) (View, error) {
	bid, err := book.NewID(id)
	if err != nil {
		return View{}, err
	}
	ts := make([]book.Tag, len(tags))
	for i, s := range tags {
		if ts[i], err = book.NewTag(s); err != nil {
			return View{}, err
		}
	}
	st := loan.Closed
	if status != "" {
		if st, err = loan.ParseStatus(status); err != nil {
			return View{}, err
		}
	}
	return View{ID: bid, Author: author, Tags: ts, Status: st}, nil
}
