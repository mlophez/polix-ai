package list

import (
	"context"
	"database/sql"
	"strings"

	"github.com/mlophez/polix-ai/examples/code/book"
)

// tagSeparator separates the tags that the query of LoadBooksSQLite aggregates in one column: the unit separator,
// which a tag of one word never holds.
const tagSeparator = "\x1f"

// loadBooksSQL is the query of LoadBooksSQLite, written against the tables of the Schemas of book and author: the
// books that meet the Criteria (a tag, the lent ones too), each with the name of its author, empty when the author
// is not in the library, and its tags in their order, ordered by id.
const loadBooksSQL = `
SELECT b.id,
       COALESCE(a.name, ''),
       b.status = ?,
       COALESCE((SELECT group_concat(t.tag, char(31) ORDER BY t.position) FROM book_tags t WHERE t.book = b.id), '')
FROM books b
LEFT JOIN authors a ON a.id = b.author
WHERE (? = '' OR EXISTS (SELECT 1 FROM book_tags t WHERE t.book = b.id AND t.tag = ?))
  AND (? OR b.status <> ?)
ORDER BY b.id`

// LoadBooksSQLite is the PortAdapter of Port.LoadBooks on SQLite: it returns the function that loads the books of the
// library of the database db straight into the ReadModel, in one query that filters, joins the authors and orders in
// the database, without the aggregates nor the repositories. It writes its SQL against the tables the Schemas of the
// adapters of book and author create; its test writes them with their Repositories, so a change of a column fails it.
// RULE: a query on SQL writes its own SQL against the Schemas of the modules it reads, in its out file: the filter,
// RULE: the join and the order run in the database, never in Go over every row.
func LoadBooksSQLite(db *sql.DB) func(context.Context, Criteria) ([]View, error) {
	return func(ctx context.Context, c Criteria) ([]View, error) {
		lent := string(book.Lent)
		rows, err := db.QueryContext(ctx, loadBooksSQL, lent, string(c.Tag), string(c.Tag), c.All, lent)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		var views []View
		for rows.Next() {
			var v View
			var tags string
			if err := rows.Scan(&v.ID, &v.Author, &v.Lent, &tags); err != nil {
				return nil, err
			}
			if tags != "" {
				v.Tags = strings.Split(tags, tagSeparator)
			}
			views = append(views, v)
		}
		return views, rows.Err()
	}
}
