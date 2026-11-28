// Package sqlite is the adapter of the books on SQLite. It holds the two halves of the storage of book: Schema, the
// tables books and book_tags, created by its DDL, the contract the queries write their SQL against; and Repository,
// which implements book.Repository over those tables. Repository translates both ways and decides nothing: it reads
// rows into books with book.RehydrateBook, never NewBook, so the domain checks the invariants of what was stored.
// It takes a *sql.DB already open: cmd/polix opens the database once, with the driver modernc.org/sqlite (pure Go,
// no cgo) and a busy_timeout, and passes it to the Schema and the Repository of every module.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mlophez/polix-ai/examples/code/author"
	"github.com/mlophez/polix-ai/examples/code/book"
)

// Schema is the tables of book in the database DB. Its DDL is the schema of the storage of book, exported once:
// a query writes its SQL against these tables and columns, and its test, which writes them with Repository, fails
// when they change. cmd/polix runs Create once, before any use case.
// RULE: in SQL the adapter exports its schema as the DDL of Schema: the queries write SQL against it, and their test
// RULE: writes it with the Repository, since the compiler cannot check a column named in SQL.
type Schema struct {
	DB *sql.DB // the database that holds the tables
}

// Repository implements book.Repository over the tables of the database DB. cmd/polix would build it once.
// Each Save and Delete is one transaction: a run that stops meanwhile leaves the book as it was or as it was saved,
// never half of it. Of two runs that save the same book at once, SQLite runs one after the other and the last one
// wins: the other waits as long as the busy_timeout of the connection.
// RULE: one adapter per technology, in adapters/<technology>/: it translates both ways and decides nothing.
// RULE: an adapter of a database writes each aggregate in one transaction: the aggregate is stored whole or not at all.
type Repository struct {
	DB *sql.DB // the database that holds the tables of Schema
}

// row is the shape of one book in the table books.
type row struct {
	id     string
	author string
	status string
	lentAt sql.NullString // RFC 3339, NULL while available
}

// ddl creates the tables of book: books, and book_tags, its tags in their order. The author is a reference by id to
// the module author, with no foreign key: the modules keep their tables apart.
const ddl = `
CREATE TABLE IF NOT EXISTS books (
	id      TEXT PRIMARY KEY,
	author  TEXT NOT NULL,
	status  TEXT NOT NULL,
	lent_at TEXT
);
CREATE TABLE IF NOT EXISTS book_tags (
	book     TEXT NOT NULL,
	tag      TEXT NOT NULL,
	position INTEGER NOT NULL,
	PRIMARY KEY (book, tag)
);`

// Repository implements book.Repository: the compiler checks it here, next to the adapter.
// RULE: the adapter asserts the interface it implements, next to it.
var _ book.Repository = Repository{}

// Create creates the tables of book when they do not exist.
func (s Schema) Create(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, ddl)
	return err
}

// Get returns the book id with its tags, rehydrated, or book.ErrNotFound.
func (r Repository) Get(ctx context.Context, id book.ID) (book.Book, error) {
	var w row
	err := r.DB.QueryRowContext(ctx, `SELECT id, author, status, lent_at FROM books WHERE id = ?`, string(id)).
		Scan(&w.id, &w.author, &w.status, &w.lentAt)
	if errors.Is(err, sql.ErrNoRows) {
		return book.Book{}, book.ErrNotFound
	}
	if err != nil {
		return book.Book{}, err
	}
	tags, err := r.tags(ctx, w.id)
	if err != nil {
		return book.Book{}, err
	}
	return rehydrate(w, tags)
}

// Save stores the whole book in one transaction: it adds its row or replaces the one with its id, and replaces its
// tags.
func (r Repository) Save(ctx context.Context, b book.Book) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		lentAt := sql.NullString{String: b.LentAt.Format(time.RFC3339Nano), Valid: !b.LentAt.IsZero()}
		if _, err := tx.ExecContext(ctx, `INSERT INTO books (id, author, status, lent_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET author = excluded.author, status = excluded.status, lent_at = excluded.lent_at`,
			string(b.ID), string(b.Author), string(b.Status), lentAt); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM book_tags WHERE book = ?`, string(b.ID)); err != nil {
			return err
		}
		for i, t := range b.Tags {
			if _, err := tx.ExecContext(ctx, `INSERT INTO book_tags (book, tag, position) VALUES (?, ?, ?)`,
				string(b.ID), string(t), i); err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete removes the book id and its tags in one transaction, or returns book.ErrNotFound and changes nothing.
func (r Repository) Delete(ctx context.Context, id book.ID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM book_tags WHERE book = ?`, string(id)); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, string(id))
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return book.ErrNotFound
		}
		return nil
	})
}

// tags returns the tags of the book id in their order.
func (r Repository) tags(ctx context.Context, id string) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT tag FROM book_tags WHERE book = ? ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// inTx runs fn in one transaction, committed when fn returns nil and rolled back otherwise.
func (r Repository) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// rehydrate turns a row and its tags into a book: always RehydrateBook, so an invalid row is the error of the domain.
// RULE: the adapter reads with Rehydrate<Aggregate>, never New<Aggregate>: an invalid row is a domain error.
func rehydrate(w row, tags []string) (book.Book, error) {
	var lentAt time.Time
	if w.lentAt.Valid {
		t, err := time.Parse(time.RFC3339Nano, w.lentAt.String)
		if err != nil {
			return book.Book{}, fmt.Errorf("book %s: lent_at: %w", w.id, err)
		}
		lentAt = t
	}
	ts := make([]book.Tag, len(tags))
	for i, t := range tags {
		ts[i] = book.Tag(t)
	}
	return book.RehydrateBook(book.ID(w.id), author.ID(w.author), ts, book.Status(w.status), lentAt)
}
