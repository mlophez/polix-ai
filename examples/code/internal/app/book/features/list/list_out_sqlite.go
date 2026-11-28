package list

import (
	"context"
	"database/sql"
	"strings"

	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
)

// tagSeparator separates the tags that the query of LoadBooksSQLite aggregates in one column: the unit separator,
// which a tag of one word never holds.
const tagSeparator = "\x1f"

// loadBooksSQL is the query of LoadBooksSQLite, written against the tables of the Schemas of book, author and loan: the
// books that meet the Filter (a tag, the lent ones too), each with the name of its author, empty when the author
// is not in the library, and its tags in their order, ordered by id.
const loadBooksSQL = `
SELECT b.id,
       COALESCE(a.name, ''),
       COALESCE(l.status, ''),
       COALESCE((SELECT group_concat(t.tag, char(31) ORDER BY t.position) FROM book_tags t WHERE t.book = b.id), '')
FROM books b
LEFT JOIN authors a ON a.id = b.author
LEFT JOIN loans l ON l.book = b.id
WHERE (? = '' OR EXISTS (SELECT 1 FROM book_tags t WHERE t.book = b.id AND t.tag = ?))
  AND (? OR COALESCE(l.status, '') <> ?)
ORDER BY b.id`

// LoadBooksSQLite is the outbound adapter of Port.LoadBooks on SQLite: it returns the function that loads the books of
// the library of the database db straight into the read model, in one query that filters, joins the authors and orders
// in the database, without the aggregates nor the repositories. It writes its SQL against the tables the Schemas of the
// adapters of book, author and loan create; its test writes them with their Repositories, so a change of a column fails
// it. Its test runs it against the Match of each specification of the Filter, so its WHERE never disagrees with the
// definition of the filter.
// RULE: a query on SQL writes its own SQL against the Schemas of the modules it reads, in its out file: the filter,
// RULE: the join and the order run in the database, never in Go over every row.
func LoadBooksSQLite(db *sql.DB) func(context.Context, Filter) ([]View, error) {
	return func(ctx context.Context, f Filter) ([]View, error) {
		tag := f.Book.Tag.String()
		rows, err := db.QueryContext(ctx, loadBooksSQL, tag, tag, f.Loan.All, string(loan.Open))
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var views []View
		for rows.Next() {
			var id, author, status, tags string
			if err := rows.Scan(&id, &author, &status, &tags); err != nil {
				return nil, err
			}
			var ts []string
			if tags != "" {
				ts = strings.Split(tags, tagSeparator)
			}
			v, err := toView(id, author, ts, status)
			if err != nil {
				return nil, err
			}
			views = append(views, v)
		}
		return views, rows.Err()
	}
}
